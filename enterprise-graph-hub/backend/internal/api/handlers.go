// Package api contains the REST HTTP handlers for health checks,
// pipeline ingestion triggers, and status endpoints.
package api

import (
	"encoding/json"
	"net/http"
	"runtime"
	"time"

	"github.com/yogeshgaikwad/enterprise-graph-hub/internal/pipeline"
)

var startTime = time.Now()

// HealthHandler returns service health — used by load balancers and monitoring.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"status":  "ok",
		"uptime":  time.Since(startTime).String(),
		"version": "1.0.0",
		"runtime": map[string]any{
			"goroutines": runtime.NumGoroutine(),
			"goVersion":  runtime.Version(),
		},
	})
}

// IngestHandler accepts a batch of records and queues them in the pipeline.
// POST /pipeline/ingest
// Body: { "systemId": "sys-123", "records": [...] }
func IngestHandler(pl *pipeline.Pipeline) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			SystemID   string           `json:"systemId"`
			EntityType string           `json:"entityType"`
			Records    []map[string]any `json:"records"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		if len(body.Records) == 0 {
			http.Error(w, "records array is empty", http.StatusBadRequest)
			return
		}

		// Convert to pipeline.Record
		records := make([]pipeline.Record, len(body.Records))
		for i, r := range body.Records {
			id, _ := r["id"].(string)
			records[i] = pipeline.Record{
				ID:         id,
				SourceID:   body.SystemID,
				EntityType: body.EntityType,
				Payload:    r,
			}
		}

		job, err := pl.Ingest(records, "API Ingest: "+body.SystemID)
		if err != nil {
			http.Error(w, "pipeline error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]any{
			"jobId":       job.ID,
			"status":      job.Status,
			"recordCount": len(records),
		})
	}
}

// PipelineStatusHandler returns the current state of all pipeline jobs.
// GET /pipeline/status
func PipelineStatusHandler(pl *pipeline.Pipeline) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"pipeline": pl.Status(),
			"jobs":     pl.ListJobs(""),
		})
	}
}
