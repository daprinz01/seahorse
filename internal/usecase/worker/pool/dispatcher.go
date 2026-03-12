package pool

import (
	"fmt"

	log "github.com/sirupsen/logrus"
	"persianblack.com/seahorse/internal/usecase/worker"
)

var WorkerChannel = make(chan chan Work)

type Collector struct {
	Work chan Work
	End  chan bool
}

func StartDispatcher(workerCount int, sw *worker.SeahorseWorker) Collector {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.worker", "microservice": "swiftbon.seahorse.worker", "function": "CreateJobs", "application": "Infra", "worker_count": workerCount}
	var i int
	var workers []Worker
	input := make(chan Work) // channel to recieve work
	end := make(chan bool)   // channel to spin down workers
	collector := Collector{Work: input, End: end}
	for i < workerCount {
		i++
		log.WithFields(fields).Debug(fmt.Sprintf("starting worker: [%d]", i))
		worker := Worker{
			ID:            i,
			Channel:       make(chan Work),
			WorkerChannel: WorkerChannel,
			End:           make(chan bool),
			JobHandler:    sw,
		}
		worker.Start()
		workers = append(workers, worker) // store worker
	}

	// start collector
	go func() {
		for {
			select {
			case <-end:
				for _, w := range workers {
					w.Stop() // stop worker
				}
				return
			case work := <-input:
				worker := <-WorkerChannel // wait for available channel
				worker <- work            // dispatch work to worker
			}
		}
	}()

	return collector
}
