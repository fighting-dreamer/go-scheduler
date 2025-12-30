package entity

import "time"


type Job struct {
	ID                     string
	CronExpression         string
	NextExecutionEpochTime int64
	Enabled                bool
	CreatedAt              time.Time
}
