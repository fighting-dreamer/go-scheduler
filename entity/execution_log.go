package entity

import "time"

type ExecutionStatus int

const (
	ExecutionStatus_PENDING ExecutionStatus = iota
	ExecutionStatus_EXECUTING
	ExecutionStatus_SUCCESS
	ExecutionStatus_FAILURE
	ExecutionStatus_INTERUPTED
)

type ExecutionLog struct {
	ID                 string
	JobID              string
	ExecutionEpochTime int64
	CreatedAt          time.Time
	StartedAt          time.Time
	WorkerID           int
	LeaseAcquiredAt    int
	LastLeaseHeartBeat time.Time
	Status             ExecutionStatus
	Output             string
	Failure            string
}
