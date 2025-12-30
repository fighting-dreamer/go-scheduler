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
	ID                 string          `json:"id,omitempty"`
	JobID              string          `json:"job_id,omitempty"`
	ExecutionEpochTime int64           `json:"execution_epoch_time,omitempty"`
	CreatedAt          time.Time       `json:"created_at,omitempty"`
	StartedAt          time.Time       `json:"started_at,omitempty"`
	WorkerID           int             `json:"worker_id,omitempty"`
	LeaseAcquiredAt    time.Time       `json:"lease_acquired_at,omitempty"`
	LastLeaseHeartBeat time.Time       `json:"last_lease_heart_beat,omitempty"`
	Status             ExecutionStatus `json:"status,omitempty"`
	Output             string          `json:"output,omitempty"`
	Failure            string          `json:"failure,omitempty"`
}
