// PipelineDashboard shows live pipeline job status with real-time subscription updates.
// Mirrors Glu's "full service profile dashboard" for automation monitoring.
import { useState } from "react";
import { usePipelineJobs, usePipelineSubscription, useTriggerIngestion } from "../../hooks/useGraphQL";
import type { PipelineJob } from "../../hooks/useGraphQL";

const STATUS_COLOURS: Record<string, string> = {
  running:   "#7c6af7",
  completed: "#3dd9a4",
  failed:    "#e05a5a",
  queued:    "#f7a36a",
  paused:    "#7a7d91",
};

interface JobRowProps {
  job: PipelineJob;
}

// JobRow subscribes to real-time updates for its specific job.
function JobRow({ job: initialJob }: JobRowProps) {
  const { data } = usePipelineSubscription(initialJob.id);
  const job = data?.pipelineJobUpdated ?? initialJob;

  return (
    <div className="job-row">
      <div className="job-header">
        <span className="job-name">{job.name}</span>
        <span
          className="job-status"
          style={{ color: STATUS_COLOURS[job.status] || "#7a7d91" }}
        >
          {job.status.toUpperCase()}
        </span>
      </div>

      {/* Progress bar */}
      <div className="progress-wrap">
        <div
          className="progress-fill"
          style={{
            width: `${(job.progress * 100).toFixed(1)}%`,
            background: STATUS_COLOURS[job.status] || "#7c6af7",
          }}
        />
      </div>
      <div className="job-meta">
        <span>{job.recordsProcessed.toLocaleString()} processed</span>
        {job.recordsFailed > 0 && (
          <span style={{ color: "#e05a5a" }}>
            {job.recordsFailed} failed
          </span>
        )}
        <span>{(job.progress * 100).toFixed(1)}%</span>
      </div>

      {job.error && <div className="job-error">{job.error}</div>}
    </div>
  );
}

// ── Main Dashboard ────────────────────────────────────────────────────────────
export function PipelineDashboard() {
  const [statusFilter, setStatusFilter] = useState<string>("");
  const { data, loading } = usePipelineJobs(statusFilter || undefined);
  const [triggerIngestion] = useTriggerIngestion();
  const [triggering, setTriggering] = useState(false);

  const jobs = data?.pipelineJobs ?? [];

  const handleTrigger = async () => {
    setTriggering(true);
    try {
      await triggerIngestion({ variables: { systemId: "sys-demo" } });
    } finally {
      setTriggering(false);
    }
  };

  // Aggregate stats
  const stats = {
    total: jobs.length,
    running: jobs.filter((j) => j.status === "running").length,
    completed: jobs.filter((j) => j.status === "completed").length,
    failed: jobs.filter((j) => j.status === "failed").length,
    totalRecords: jobs.reduce((sum, j) => sum + j.recordsProcessed, 0),
  };

  return (
    <div className="pipeline-dashboard">
      {/* Stats row */}
      <div className="stats-row">
        {[
          { label: "Total Jobs", value: stats.total, color: "#e2e4ef" },
          { label: "Running",    value: stats.running,   color: "#7c6af7" },
          { label: "Completed",  value: stats.completed, color: "#3dd9a4" },
          { label: "Failed",     value: stats.failed,    color: "#e05a5a" },
          { label: "Records",    value: stats.totalRecords.toLocaleString(), color: "#f7a36a" },
        ].map((s) => (
          <div key={s.label} className="stat-card">
            <div className="stat-value" style={{ color: s.color }}>{s.value}</div>
            <div className="stat-label">{s.label}</div>
          </div>
        ))}
      </div>

      {/* Controls */}
      <div className="pipeline-controls">
        <select
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value)}
          className="filter-select"
        >
          <option value="">All statuses</option>
          <option value="running">Running</option>
          <option value="completed">Completed</option>
          <option value="failed">Failed</option>
          <option value="queued">Queued</option>
        </select>

        <button
          className="trigger-btn"
          onClick={handleTrigger}
          disabled={triggering}
        >
          {triggering ? "Triggering…" : "▶ Trigger Ingestion"}
        </button>
      </div>

      {/* Job list */}
      <div className="job-list">
        {loading && <div className="loading-msg">Loading jobs…</div>}
        {!loading && jobs.length === 0 && (
          <div className="empty-msg">No pipeline jobs yet. Trigger one above.</div>
        )}
        {jobs.map((job) => (
          <JobRow key={job.id} job={job} />
        ))}
      </div>
    </div>
  );
}
