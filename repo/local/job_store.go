package local

import (
	"errors"
	"time"

	"github.com/fighting-dreamer/go-scheduler/entity"
	"github.com/google/uuid"
)

type LocalJobStore struct {
	jobList []*entity.Job
}

func NewLocalJobStore() *LocalJobStore {
	return &LocalJobStore{
		jobList: make([]*entity.Job, 0),
	}
}

func (ljs *LocalJobStore) Add(j entity.Job) (*entity.Job, error) {
	j.ID = uuid.New().String()
	j.CreatedAt = time.Now()

	ljs.jobList = append(ljs.jobList, &j)
	return &j, nil
}

func (ljs *LocalJobStore) Get(jobID string) (*entity.Job, error) {
	for i := 0; i < len(ljs.jobList); i++ {
		if ljs.jobList[i].ID == jobID {
			return ljs.jobList[i], nil
		}
	}
	return nil, errors.New("Job not found")
}

func (ljs *LocalJobStore) Remove(jobID string) error {
	for i := 0; i < len(ljs.jobList); i++ {
		if ljs.jobList[i].ID == jobID {
			ljs.jobList[i] = ljs.jobList[len(ljs.jobList)-1]
			ljs.jobList = ljs.jobList[:len(ljs.jobList)-1]
			return nil
		}
	}
	return errors.New("Job not found")
}

func (ljs *LocalJobStore) ToggleStatus(jobID string) (bool, error) {
	for i := 0; i < len(ljs.jobList); i++ {
		if ljs.jobList[i].ID == jobID {
			ljs.jobList[i].Enabled = !ljs.jobList[i].Enabled
			return ljs.jobList[i].Enabled, nil
		}
	}
	return false, errors.New("Job not found")
}

func (ljs *LocalJobStore) FindJobsToRunBetweenDuration(start int64, end int64) ([]*entity.Job, error) {
	res := []*entity.Job{}
	for i := 0; i < len(ljs.jobList); i++ {
		if ljs.jobList[i].NextExecutionEpochTime >= start && ljs.jobList[i].NextExecutionEpochTime < end {
			res = append(res, ljs.jobList[i])
		}
	}
	return res, nil
}
