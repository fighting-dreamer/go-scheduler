package coordinator

import "github.com/fighting-dreamer/go-scheduler/repo/db"

// its responsibility is to find hte next set of jobs to run and enqueue them to worker
type Coordinator struct {
	s *db.Store
}

func NewCoordinator(s *db.Store) *Coordinator {
	return &Coordinator{
		s: s,
	}
}

func (c Coordinator) FindJobsToRun() error {
	s.
	return nil
}
