package local

import (
	"fmt"
	"time"

	"github.com/fighting-dreamer/go-scheduler/entity"
	"github.com/google/uuid"
)

type LocalExecutionLogRepo struct {
	logList []*entity.ExecutionLog
}

func NewLocalExecutionLogRepo() *LocalExecutionLogRepo {
	return &LocalExecutionLogRepo{
		logList: make([]*entity.ExecutionLog, 0),
	}
}

func (r *LocalExecutionLogRepo) Add(el entity.ExecutionLog) (*entity.ExecutionLog, error) {
	el.ID = uuid.NewString()
	el.CreatedAt = time.Now()
	el.Status = entity.ExecutionStatus_PENDING
	
	r.logList = append(r.logList, &el)
	return &el, nil
}

func (r *LocalExecutionLogRepo) Get(id string) (*entity.ExecutionLog, error) {
	for _, el := range r.logList {
		if el.ID == id {
			return el, nil
		}
	}
	return nil, fmt.Errorf("execution log not found")
}

func (r *LocalExecutionLogRepo) UpdateStartedAt(id string, t int64) error {
	el, err := r.Get(id)
	if err != nil {
		return err
	}
	el.StartedAt = time.Unix(t, 0)
	return nil
}

func (r *LocalExecutionLogRepo) AssignWorker(id string, workerID int, t int64) error {
	el, err := r.Get(id)
	if err != nil {
		return err
	}
	el.WorkerID = workerID
	el.LastLeaseHeartBeat = time.Unix(t, 0)
	return nil
}

func (r *LocalExecutionLogRepo) UpdateLastLeaseHeartBeat(id string, t int64) error {
	el, err := r.Get(id)
	if err != nil {
		return err
	}
	el.LastLeaseHeartBeat = time.Unix(t, 0)
	return nil
}

func (r *LocalExecutionLogRepo) UpdateStatus(id string, newStatus entity.ExecutionStatus) error {
	el, err := r.Get(id)
	if err != nil {
		return err
	}
	el.Status = newStatus
	return nil
}

func (r *LocalExecutionLogRepo) UpdateOutput(id string, output string) error {
	el, err := r.Get(id)
	if err != nil {
		return err
	}
	el.Output = output
	return nil
}

func (r *LocalExecutionLogRepo) UpdateFailure(id string, failure string) error {
	el, err := r.Get(id)
	if err != nil {
		return err
	}
	el.Failure = failure
	return nil
}
