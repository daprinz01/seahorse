package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	log "github.com/sirupsen/logrus"
	seahorseDb "persianblack.com/seahorse/internal/usecase/repo/seahorse"
)

func (sw *SeahorseWorker) CreateJobs(jobCount int) []any {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.worker", "microservice": "swiftbon.seahorse.worker", "function": "CreateJobs", "application": "Infra", "job_count": jobCount}

	// log.WithFields(fields).Trace("checking if there are new messages to send to consumers")
	result := make([]any, jobCount)
	tx, err := sw.pg.Db.Begin(context.Background())
	if err != nil {
		log.WithFields(fields).WithFields(fields).WithError(err).Error("error occured while trying to create db transaction")
		return nil
	}
	repoWithTx := sw.pg.Queries.WithTx(tx)
	consumerProcessingQueue, err := repoWithTx.GetNewEventsToProcess(context.Background(), int32(jobCount))
	if err != nil {
		log.WithFields(fields).WithError(err).Error("error occured while fetching new events from the consumer queue")
		return nil
	}
	for _, event := range consumerProcessingQueue {
		err := repoWithTx.MarkMessageForProcessing(context.Background(), event.ID)
		if err != nil {
			log.WithFields(fields).WithError(err).Error("error occured while marking new event as processing")
			return nil
		}
	}
	defer tx.Rollback(context.Background())

	// defer repoWithTx.Close()
	for index, event := range consumerProcessingQueue {
		result[index] = event
	}
	eventsCount := len(consumerProcessingQueue)
	if eventsCount > 0 {
		log.WithFields(fields).Info(fmt.Sprintf("fetched [%d] new event jobs from queue", eventsCount))
	}
	//If the number of new events are not up to the job count limit, get some failed events and add to the queue
	if eventsCount < int(jobCount) {
		nextEventsCount := int(jobCount) - eventsCount

		failedEvents, err := repoWithTx.GetFailedNewEventsForRetrial(context.Background(), int32(nextEventsCount))
		if err != nil {
			log.WithFields(fields).WithError(err).Error("error occured while fetching failed events from the consumer queue")
			return nil
		}
		for _, event := range failedEvents {
			err := repoWithTx.MarkMessageForProcessing(context.Background(), event.ID)
			if err != nil {
				log.WithFields(fields).WithError(err).Error("error occured while marking failed event as processing")
				return nil
			}
		}

		for i, j := eventsCount, 0; j < len(failedEvents); j++ {
			result[i] = failedEvents[j]
			i++
		}

		eventsCount = eventsCount + len(failedEvents)
		// if len(failedEvents) > 0 {
		// 	log.WithFields(fields).Info(fmt.Sprintf("added [%d] failed event jobs from queue", len(failedEvents)))
		// }
	}

	//If the number of new events are not up to the job count limit, get some unprocessed events and add to the queue
	if eventsCount < int(jobCount) {
		nextEventsCount := int(jobCount) - eventsCount

		unprocessedEvents, err := repoWithTx.GetUnprocessedEvents(context.Background(), seahorseDb.GetUnprocessedEventsParams{
			Limit:     int32(nextEventsCount),
			CreatedAt: pgtype.Timestamptz{Time: time.Now().Add(time.Second * time.Duration(sw.config.RetryEventsAfter)), Valid: true},
		})
		if err != nil {
			log.WithFields(fields).WithError(err).Error("error occured while fetching unprocessed event from the consumer queue")
			return nil
		}
		for _, event := range unprocessedEvents {
			err := repoWithTx.MarkMessageForProcessing(context.Background(), event.ID)
			if err != nil {
				log.WithFields(fields).WithError(err).Error("error occured while marking unprocessed event as processing")
				return nil
			}
		}

		for i, j := eventsCount, 0; j < len(unprocessedEvents); j++ {
			result[i] = unprocessedEvents[j]
			i++
		}
		eventsCount = eventsCount + len(unprocessedEvents)
		// if len(unprocessedEvents) > 0 {
		// 	log.WithFields(fields).Info(fmt.Sprintf("added [%d] unprocessed event jobs from queue", len(unprocessedEvents)))
		// }
	}
	// If the number of new events are not up to the job count limit, get some failed unprocessed events and add to the queue
	if eventsCount < int(jobCount) {
		nextEventsCount := int(jobCount) - eventsCount

		failedEvents, err := repoWithTx.GetUnprocessedEventsForRetrial(context.Background(), seahorseDb.GetUnprocessedEventsForRetrialParams{
			Limit:     int32(nextEventsCount),
			CreatedAt: pgtype.Timestamptz{Time: time.Now().Add(time.Second * time.Duration(sw.config.RetryEventsAfter)), Valid: true},
		})
		if err != nil {
			log.WithFields(fields).WithError(err).Error("error occured while fetching failed unprocessed events from the consumer queue")
			return nil
		}
		for _, event := range failedEvents {
			err := repoWithTx.MarkMessageForProcessing(context.Background(), event.ID)
			if err != nil {
				log.WithFields(fields).WithError(err).Error("error occured while marking failed unprocessed event as processing")
				return nil
			}
		}

		for i, j := eventsCount, 0; j < len(failedEvents); j++ {
			result[i] = failedEvents[j]
			i++
		}
		eventsCount = eventsCount + len(failedEvents)
		// if len(failedEvents) > 0 {
		// 	log.WithFields(fields).Info(fmt.Sprintf("added [%d] failed unprocessed event jobs from queue", len(failedEvents)))
		// }
	}
	err = tx.Commit(context.Background())
	if err != nil {
		log.WithFields(fields).WithError(err).Error("error occured in transaction while marking new event as processing")
		return nil
	}
	//clean up the list
	if eventsCount < int(jobCount) {
		reducedResult := make([]any, eventsCount)
		for i := range eventsCount {
			reducedResult[i] = result[i]
		}
		return reducedResult
	}
	return result
}

// mimics any type of job that can be run concurrently
func (sw *SeahorseWorker) DoWork(workItem any, id int, wg *sync.WaitGroup) {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.worker", "microservice": "swiftbon.seahorse.worker", "function": "SendConsumerEvent", "application": "Infra", "workerId": id}
	defer wg.Done()
	value, _ := json.Marshal(workItem)
	log.WithFields(fields).Trace(fmt.Sprintf("DoWork event received: %s", value))
	switch event := workItem.(type) {
	case seahorseDb.GetNewEventsToProcessRow:
		err := sw.ConsumeNewEvent(event)
		if err != nil {
			log.WithFields(fields).WithError(err).Error("error occured while consuming new event")
		}
		log.WithFields(fields).Trace(fmt.Sprintf("worker [%d] - handled event [%x] from the new event queue", id, event.ID.Bytes))
	case seahorseDb.GetFailedNewEventsForRetrialRow:
		err := sw.ConsumeFailedEvent(event)
		if err != nil {
			log.WithFields(fields).WithError(err).Error("error occured while consuming failed event")
		}
		log.WithFields(fields).Trace(fmt.Sprintf("worker [%d] - handled event [%x] from the failed event queue", id, event.ID.Bytes))
	case seahorseDb.GetUnprocessedEventsRow:
		err := sw.ConsumeUnprocessedEvent(event)
		if err != nil {
			log.WithFields(fields).WithError(err).Error("error occured while consuming failed event")
		}
		log.WithFields(fields).Trace(fmt.Sprintf("worker [%d] - handled event [%x] from the failed event queue", id, event.ID.Bytes))
	case seahorseDb.GetUnprocessedEventsForRetrialRow:
		err := sw.ConsumeFailedUnprocessedEvent(event)
		if err != nil {
			log.WithFields(fields).WithError(err).Error("error occured while consuming failed event")
		}
		log.WithFields(fields).Trace(fmt.Sprintf("worker [%d] - handled event [%x] from the failed event queue", id, event.ID.Bytes))
	default:
		val, _ := json.Marshal(workItem)
		log.WithFields(fields).Trace(fmt.Sprintf("unhandled event type received: %s. Type: %t", val, workItem))
	}
}
