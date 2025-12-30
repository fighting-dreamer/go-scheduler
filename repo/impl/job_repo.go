package impl

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/fighting-dreamer/go-scheduler/entity"
	"github.com/fighting-dreamer/go-scheduler/repo/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/robfig/cron/v3"
)

type LocalJobRepo struct {
	s          *db.Store
	cronParser cron.Parser
}

func NewLocalJobRepo(s *db.Store) *LocalJobRepo {
	return &LocalJobRepo{
		s:          s,
		cronParser: cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow),
	}
}

func HelperGetNextScheduleTime(cronparser cron.Parser, expression string) (time.Time, error) {
	schedule, err := cronparser.Parse(expression)
	if err != nil {
		return time.Time{}, err
	}
	return schedule.Next(time.Now()), nil
}

func (ljr *LocalJobRepo) Add(j entity.Job) (*entity.Job, error) {
	var pguuid pgtype.UUID
	err := pguuid.Scan(uuid.NewString())
	if err != nil {
		return nil, err
	}
	nextExecutionTime, err := HelperGetNextScheduleTime(ljr.cronParser, j.CronExpression)
	if err != nil {
		return nil, err
	}

	jt, err := ljr.s.AddJob(context.Background(), db.AddJobParams{
		ID:                     pguuid,
		CronExpression:         j.CronExpression,
		NextExecutionEpochTime: nextExecutionTime.Local().Unix(),
		Operation:              fmt.Sprintf("%d", rand.Intn(10)),
		Enabled:                true,
	})
	if err != nil {
		return nil, err
	}
	j = db.JobTableToJobEntity(jt)
	return &j, nil
}

func (ljr *LocalJobRepo) Get(jobID string) (*entity.Job, error) {
	panic("not implemented") // TODO: Implement
}

func (ljr *LocalJobRepo) Remove(jobID string) error {
	panic("not implemented") // TODO: Implement
}

func (ljr *LocalJobRepo) FindJobsToRunBetweenDuration(start int64, end int64) ([]*entity.Job, error) {
	panic("not implemented") // TODO: Implement
}

func (ljr *LocalJobRepo) ToggleStatus(jobID string) (bool, error) {
	panic("not implemented") // TODO: Implement
}
