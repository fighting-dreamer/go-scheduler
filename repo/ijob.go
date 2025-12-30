package repo

import "github.com/fighting-dreamer/go-scheduler/entity"

type IJobRepo interface {
	Add(j entity.Job) (*entity.Job, error)
	Get(jobID string) (*entity.Job, error)
	Remove(jobID string) error
	FindJobsToRunBetweenDuration(start int64, end int64) ([]*entity.Job, error)
	ToggleStatus(jobID string) (bool, error)
}

type IExecutionLogRepo interface {
	Add(el entity.ExecutionLog) (*entity.ExecutionLog, error)
	Get(id string) (*entity.ExecutionLog, error)
	UpdateStartedAt(id string, t int64) error
	AssignWorker(id string, workerID int, t int64) error
	UpdateLastLeaseHeartBeat(id string, t int64) error
	UpdateStatus(id string, newStatus entity.ExecutionStatus) error
	UpdateOutput(id string, output string) error
	UpdateFailure(id string, failure string) error
}
