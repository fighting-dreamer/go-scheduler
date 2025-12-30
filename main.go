package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/fighting-dreamer/go-scheduler/entity"
	"github.com/fighting-dreamer/go-scheduler/repo/db"
	"github.com/fighting-dreamer/go-scheduler/repo/local"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func localStore() {
	// Initialize repositories
	jobStore := local.NewLocalJobStore()
	executionLogRepo := local.NewLocalExecutionLogRepo()

	// Create a new job
	newJob := entity.Job{
		CronExpression: "*/5 * * * *",
		Enabled:        true,
	}

	// Add the job
	addedJob, err := jobStore.Add(newJob)
	if err != nil {
		fmt.Println("Error adding job:", err)
		return
	}
	fmt.Println("Added job:", addedJob)

	// Get the job
	retrievedJob, err := jobStore.Get(addedJob.ID)
	if err != nil {
		fmt.Println("Error getting job:", err)
		return
	}
	fmt.Println("Retrieved job:", retrievedJob)

	// Toggle job status
	status, err := jobStore.ToggleStatus(addedJob.ID)
	if err != nil {
		fmt.Println("Error toggling job status:", err)
		return
	}
	fmt.Println("Toggled job status, new status (enabled):", status)

	// Create an execution log
	executionLog := entity.ExecutionLog{
		ID:                 uuid.New().String(),
		JobID:              addedJob.ID,
		ExecutionEpochTime: time.Now().Unix(),
		Status:             entity.ExecutionStatus_PENDING,
	}

	// Add the execution log
	addedLog, err := executionLogRepo.Add(executionLog)
	if err != nil {
		fmt.Println("Error adding execution log:", err)
		return
	}
	fmt.Println("Added execution log:", addedLog)

	// Get the execution log
	retrievedLog, err := executionLogRepo.Get(addedLog.ID)
	if err != nil {
		fmt.Println("Error getting execution log:", err)
		return
	}
	fmt.Println("Retrieved execution log:", retrievedLog)
}

func usingLocalPostgres() {
	ctx := context.Background()

	DATABASE_URL := "postgres://postgres:password@localhost:5432/scheduler?sslmode=disable"
	pool, err := pgxpool.New(ctx, DATABASE_URL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create connection pool: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	store := db.NewStore(pool)

	var pgUUID pgtype.UUID
	err = pgUUID.Scan(uuid.NewString())
	if err != nil {
		log.Fatal(err)
	}
	res, err := store.AddJob(ctx, db.AddJobParams{
		ID:                     pgUUID,
		CronExpression:         "*/1 * * * *",
		NextExecutionEpochTime: time.Now().Unix(),
		Enabled:                true,
	})
	if err != nil {
		log.Fatalf("Add job failed: %v", err)
	}
	fmt.Println("Added job:", res)
}

func main() {
	usingLocalPostgres()
}
