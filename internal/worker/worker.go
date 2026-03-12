package worker

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
	"persianblack.com/seahorse/config"
	"persianblack.com/seahorse/internal/usecase/repo"
	"persianblack.com/seahorse/internal/usecase/webapi"
	"persianblack.com/seahorse/internal/usecase/worker"
	"persianblack.com/seahorse/internal/usecase/worker/pool"
	"persianblack.com/seahorse/pkg/logger"
	"persianblack.com/seahorse/pkg/postgres"
)

func Run(cfg *config.Config) {
	logger.New(cfg.Log)
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.worker", "microservice": "swiftbon.seahorse.worker", "function": "Run", "application": "Infra"}
	// Repository
	pg, err := postgres.New(cfg, postgres.MaxPoolSize(cfg.PG.PoolMax))
	if err != nil {
		log.WithFields(fields).WithError(err).Fatal(fmt.Errorf("worker - Run - postgres.New: %w", err))
	}
	defer pg.Close()

	// Worker
	seahorseWorker := worker.New(
		repo.New(pg),
		pg,
		webapi.New(cfg),
		&cfg.Worker,
	)

	collector := pool.StartDispatcher(cfg.Worker.WorkerCount, seahorseWorker)
	// Waiting signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)
	var wg sync.WaitGroup
run:
	for {
		select {
		case s := <-interrupt:
			log.WithFields(fields).Info("worker - Run - signal: " + s.String())
			//handle cleanup here
			wg.Wait()
			log.WithFields(fields).Info("worker - Run - signal: Gracefully completed running worker processes. Shutting down worker.")
			collector.End <- true
			break run
		default:
			for i, job := range seahorseWorker.CreateJobs(cfg.Worker.JobCount) {
				wg.Add(1)
				collector.Work <- pool.Work{Job: job, ID: i, WG: &wg}
			}
		}
	}
}
