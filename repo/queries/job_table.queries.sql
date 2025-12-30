-- name: AddJob :one
INSERT INTO job_table(id, cron_expression, next_execution_epoch_time, enabled) 
VALUES($1, $2, $3, $4)
RETURNING *;

-- name: GetJob :one
SELECT * FROM job_table
WHERE id=$1;

-- name: RemoveJob :exec
DELETE FROM job_table WHERE id=$1;

-- name: ToggleJobStatus :exec
UPDATE job_table
SET enabled= CASE
    WHEN enabled = 0 THEN 1
    ELSE 0
END
WHERE id = $1;