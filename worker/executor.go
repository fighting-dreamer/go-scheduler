package worker

import (
	"github.com/fighting-dreamer/go-scheduler/entity"
	"github.com/fighting-dreamer/go-scheduler/repo/db"
)

type Executor struct {
	jobCh chan entity.Job
	capacity int
	s *db.Store
}

func NewExecutor(cap int) *Executor {
	return &Executor{
		jobCh:    make(chan entity.Job),
		capacity: cap,
	}
}

func (e *Executor) Listen() {
	for j := range e.jobCh {
		go func() {

		}(j)
	}
}