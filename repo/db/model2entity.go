package db

import "github.com/fighting-dreamer/go-scheduler/entity"

func JobTableToJobEntity(jt JobTable) entity.Job {
	return entity.Job{
		ID:                     jt.ID.String(),
		CronExpression:         jt.CronExpression,
		NextExecutionEpochTime: jt.NextExecutionEpochTime,
		Enabled:                jt.Enabled,
		CreatedAt:              jt.CreatedAt.Time,
	}
}

func ExecutionLogTableToExecutionLog(elt ExecutionLogTable) entity.ExecutionLog {
	return entity.ExecutionLog{
		ID:                 elt.ID.String(),
		JobID:              elt.JobID.String(),
		ExecutionEpochTime: elt.ExecutionEpochTime,
		CreatedAt:          elt.CreatedAt.Time,
		StartedAt:          elt.StartedAt.Time,
		WorkerID:           int(elt.WorkerID.Int32),
		LeaseAcquiredAt:    elt.LeaseAcquiredAt.Time,
		LastLeaseHeartBeat: elt.LastLeaseHeartbeat.Time,
		Status:             entity.ExecutionStatus(elt.Status),
		Output:             elt.Output.String,
		Failure:            elt.Failure.String,
	}
}
