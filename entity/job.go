package entity

import "time"

type Job struct {
	ID                     string    `json:"id,omitempty"`
	CronExpression         string    `json:"cron_expression,omitempty"`
	NextExecutionEpochTime int64     `json:"next_execution_epoch_time,omitempty"`
	Enabled                bool      `json:"enabled,omitempty"`
	CreatedAt              time.Time `json:"created_at,omitempty"`
}
