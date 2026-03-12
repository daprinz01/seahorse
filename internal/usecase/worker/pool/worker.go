package pool

import (
	"fmt"
	"sync"

	log "github.com/sirupsen/logrus"
)

type Work struct {
	ID  int
	Job interface{}
	WG  *sync.WaitGroup
}

type Worker struct {
	ID            int
	WorkerChannel chan chan Work
	Channel       chan Work
	End           chan bool
	JobHandler    SeahorseJobs
}

// start worker
func (w *Worker) Start() {
	go func() {
		for {
			w.WorkerChannel <- w.Channel
			select {
			case job := <-w.Channel:
				// do work
				w.JobHandler.DoWork(job.Job, w.ID, job.WG)
			case <-w.End:
				return
			}
		}
	}()
}

// end worker
func (w *Worker) Stop() {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.worker", "microservice": "swiftbon.seahorse.worker", "function": "worker.Stop", "application": "Infra"}
	log.WithFields(fields).Info(fmt.Sprintf("worker [%d] is stopping", w.ID))
	w.End <- true
}
