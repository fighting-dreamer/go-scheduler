CREATE TABLE IF NOT EXISTS job_table (
    id UUID PRIMARY KEY,
    cron_expression TEXT NOT NULL,
    next_execution_epoch_time BIGINT NOT NULL,
    operation TEXT NOT NULL,
    enabled BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);