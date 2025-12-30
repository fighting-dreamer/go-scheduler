CREATE TABLE IF NOT EXISTS execution_log_table (
    id UUID PRIMARY KEY,
    job_id UUID NOT NULL, -- REFERENCES job_table(id) ON DELETE CASCADE,
    execution_epoch_time BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMPTZ,
    worker_id INTEGER,
    lease_acquired_at TIMESTAMPTZ,
    last_lease_heartbeat TIMESTAMPTZ,
    status INTEGER NOT NULL,
    output TEXT,
    failure TEXT
);

-- CREATE INDEX IF NOT EXISTS execution_log_job_id_idx ON execution_log_table (job_id);
-- CREATE INDEX IF NOT EXISTS execution_log_status_idx ON execution_log_table (status);
