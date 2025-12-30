--name AddJob :one
INSERT INTO job_table(id, cron_expression, next_execution_epoch_time, is_enabled) 
VALUES($1, $2, $3, $4);