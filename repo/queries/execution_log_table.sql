-- name: AddExecutionLog :one
INSERT INTO execution_log_table(id, job_id, execution_epoch_time, status)
VALUES($1, $2, $3, $4)
RETURNING *;

-- name: GetExecutionLog :one
SELECT * FROM execution_log_table
WHERE id=$1;

-- name: UpdateStartedAtForExecutionLog :exec
UPDATE execution_log_table
SET started_at=$2
WHERE id=$1;

-- name: AssignWorkerForExecutionLog :exec
UPDATE execution_log_table
SET worker_id=$2, lease_acquired_at=$3
WHERE id=$1;

-- name: UpdateLastLeaseHeartbeatForExecutionLog :exec
UPDATE execution_log_table
SET last_lease_heartbeat=$2
WHERE id=$1;

-- name: UpdateStatusForExecutionLog :exec
UPDATE execution_log_table
SET status=$2
WHERE id=$1;

-- name: UpdateOutputForExecutionLog :exec
UPDATE execution_log_table
SET output=$2
WHERE id=$1;

-- name: UpdateFailureForExecutionLog :exec
UPDATE execution_log_table
SET failure=$2
WHERE id=$1;