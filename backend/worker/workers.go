package main

import (
	"context"
	"log"
	"os"

	tasks "backend/asynq"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
)

const redisAddr = "redis:6379" //redis is its own separate container, using 127.0.0.1 is the backend where redis is not active

func main() {
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr},
		asynq.Config{
			// Specify how many concurrent workers to use
			Concurrency: 15,
			// Optionally specify multiple queues with different priority.
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
			// See the godoc for other configuration options
		},
	)

	// mux maps a type to a handler
	mux := asynq.NewServeMux()
	dbURL := os.Getenv("DOCKER_URL")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL")
	}
	db, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal("Failed to connect to db: ", err)
	}
	mux.Handle(tasks.TypeAnalyzeMaterials, tasks.HandleMaterialsTask(db)) //passes db
	// ...register other handlers...

	if err := srv.Run(mux); err != nil {
		log.Fatalf("could not run server: %v", err)
	}
}
