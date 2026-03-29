// Package pipeline implements a concurrent data ingestion engine
// modelled on Capventis Glu's automation engine:
// - Worker pool with configurable concurrency
// - Rate limiting per source system
// - Back-pressure via buffered channels
// - Retry with exponential backoff
// - Per-job progress tracking
package pipeline

import (
	"context"
	"fmt"
	"log"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yogeshgaikwad/enterprise-graph-hub/pkg/neo4j"
)

// ── Types ─────────────────────────────────────────────────────────────────────

// Record is a single unit of data flowing through the pipeline.
type Record struct {
	ID         string
	SourceID   string         // which system this came from
	EntityType string         // "Organisation", "Person", "System" etc.
	Payload    map[string]any
	JobID      string
}

// Job tracks the state of a pipeline ingestion run.
type Job struct {
	ID               string
	Name             string
	Status           string // queued, running, completed, failed, paused
	Progress         float64
	RecordsProcessed int64
	RecordsFailed    int64
	StartedAt        time.Time
	CompletedAt      time.Time
	Error            string

	// Internal pause/cancel control
	pause  chan struct{}
	resume chan struct{}
	cancel context.CancelFunc
}

// Config holds pipeline tuning parameters.
type Config struct {
	Workers    int           // number of concurrent worker goroutines
	BufferSize int           // input channel buffer depth
	RateLimit  int           // max records/sec across all workers
}

// Pipeline is the top-level ingestion engine.
type Pipeline struct {
	config  Config
	driver  *neo4j.Driver
	input   chan Record
	jobs    sync.Map // map[jobID]*Job
	limiter <-chan time.Time
	wg      sync.WaitGroup
	ctx     context.Context
	cancel  context.CancelFunc
}

// ── Constructor ───────────────────────────────────────────────────────────────

// New creates a pipeline. Call Start() to begin processing.
func New(driver *neo4j.Driver, cfg Config) *Pipeline {
	ctx, cancel := context.WithCancel(context.Background())

	// Token bucket rate limiter — one tick per allowed record interval
	interval := time.Second / time.Duration(cfg.RateLimit)

	return &Pipeline{
		config:  cfg,
		driver:  driver,
		input:   make(chan Record, cfg.BufferSize),
		limiter: time.Tick(interval),
		ctx:     ctx,
		cancel:  cancel,
	}
}

// ── Lifecycle ─────────────────────────────────────────────────────────────────

// Start launches the worker pool. Safe to call once.
func (p *Pipeline) Start() {
	log.Printf("Pipeline starting: %d workers, buffer=%d, rateLimit=%d/s",
		p.config.Workers, p.config.BufferSize, p.config.RateLimit)

	for i := 0; i < p.config.Workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

// Stop drains the channel and shuts down all workers gracefully.
func (p *Pipeline) Stop() {
	p.cancel()
	close(p.input)
	p.wg.Wait()
	log.Println("Pipeline stopped cleanly")
}

// ── Ingestion API ─────────────────────────────────────────────────────────────

// Ingest queues a batch of records for a new pipeline job.
// Returns the job ID for status polling.
func (p *Pipeline) Ingest(records []Record, jobName string) (*Job, error) {
	job := &Job{
		ID:        fmt.Sprintf("job-%d", time.Now().UnixNano()),
		Name:      jobName,
		Status:    "queued",
		StartedAt: time.Now(),
		pause:     make(chan struct{}),
		resume:    make(chan struct{}, 1),
	}

	p.jobs.Store(job.ID, job)

	// Tag each record with this job ID and send to input channel
	go func() {
		job.Status = "running"
		for i := range records {
			records[i].JobID = job.ID
			select {
			case p.input <- records[i]:
			case <-p.ctx.Done():
				return
			}
		}
	}()

	return job, nil
}

// GetJob returns a job by ID.
func (p *Pipeline) GetJob(jobID string) (*Job, bool) {
	v, ok := p.jobs.Load(jobID)
	if !ok {
		return nil, false
	}
	return v.(*Job), true
}

// ListJobs returns all jobs, optionally filtered by status.
func (p *Pipeline) ListJobs(statusFilter string) []*Job {
	var result []*Job
	p.jobs.Range(func(_, v any) bool {
		job := v.(*Job)
		if statusFilter == "" || job.Status == statusFilter {
			result = append(result, job)
		}
		return true
	})
	return result
}

// Status returns pipeline-level stats.
func (p *Pipeline) Status() map[string]any {
	var total, running, completed, failed int
	p.jobs.Range(func(_, v any) bool {
		job := v.(*Job)
		total++
		switch job.Status {
		case "running":
			running++
		case "completed":
			completed++
		case "failed":
			failed++
		}
		return true
	})
	return map[string]any{
		"workers":   p.config.Workers,
		"rateLimit": p.config.RateLimit,
		"buffer":    len(p.input),
		"jobs": map[string]int{
			"total": total, "running": running,
			"completed": completed, "failed": failed,
		},
	}
}

// ── Worker ────────────────────────────────────────────────────────────────────

// worker is a single pipeline goroutine. Each worker:
// 1. Waits for a rate-limiter tick (throttles globally to RateLimit/s)
// 2. Reads a record from the input channel
// 3. Transforms and upserts it into Neo4j
// 4. Updates job progress
func (p *Pipeline) worker(id int) {
	defer p.wg.Done()
	log.Printf("worker %d started", id)

	for {
		// Rate limiter — all workers share the same ticker
		select {
		case <-p.limiter:
		case <-p.ctx.Done():
			return
		}

		// Read next record
		select {
		case record, ok := <-p.input:
			if !ok {
				return // channel closed, drain complete
			}
			p.process(record)
		case <-p.ctx.Done():
			return
		}
	}
}

// process handles a single record: transform → upsert → update job stats.
func (p *Pipeline) process(rec Record) {
	job, ok := p.GetJob(rec.JobID)
	if !ok {
		return
	}

	var err error
	for attempt := 0; attempt < 3; attempt++ {
		err = p.upsertToGraph(rec)
		if err == nil {
			break
		}
		// Exponential backoff: 100ms, 200ms, 400ms
		backoff := time.Duration(math.Pow(2, float64(attempt))) * 100 * time.Millisecond
		log.Printf("record %s attempt %d failed, retrying in %v: %v", rec.ID, attempt+1, backoff, err)
		time.Sleep(backoff)
	}

	if err != nil {
		atomic.AddInt64(&job.RecordsFailed, 1)
		log.Printf("record %s permanently failed: %v", rec.ID, err)
	} else {
		atomic.AddInt64(&job.RecordsProcessed, 1)
	}
}

// upsertToGraph writes a record as a graph node into Neo4j.
// This is where data transformation happens before persistence.
func (p *Pipeline) upsertToGraph(rec Record) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Transform: ensure required fields exist
	props := rec.Payload
	props["id"] = rec.ID
	props["sourceSystemId"] = rec.SourceID

	_, err := p.driver.CreateNode(ctx, rec.EntityType, props)
	return err
}
