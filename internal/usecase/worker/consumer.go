package worker

import (
	"context"
	"encoding/json"
	"fmt"

	log "github.com/sirupsen/logrus"
	"persianblack.com/seahorse/internal/models"
	seahorseDb "persianblack.com/seahorse/internal/usecase/repo/seahorse"
)

func (sw SeahorseWorker) ConsumeNewEvent(event seahorseDb.GetNewEventsToProcessRow) error {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.worker", "microservice": "swiftbon.seahorse.worker", "function": "ConsumeNewEvent", "application": "Infra", "consumer_message_queue_id": event.ID, "consumer_group": event.ConsumerGroupName, "topic": event.ConsumerTopicName}
	value, _ := json.Marshal(event)
	log.WithFields(fields).Debug(fmt.Sprintf("ConsumeNewEvent received: %s ", value))
	err := sw.webAPI.SendConsumerEvent(&models.ConsumerEvents{
		ID:        event.ID.Bytes,
		TopicName: event.ConsumerTopicName,
		Message:   event.Message,
		Server:    event.ServerAddress,
	}, fields)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("failed to send message to consumer")
		err = sw.repo.IncrementNewMessageRetryCount(context.Background(), event.ID)
		if err != nil {
			log.WithFields(fields).WithError(err).Error("failed to mark increment new event retry count")
			return err
		}
		return err
	}
	err = sw.repo.MarkMessageAsSent(context.Background(), event.ID)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("failed to mark event as sent")
		err = sw.repo.IncrementNewMessageRetryCount(context.Background(), event.ID)
		if err != nil {
			log.WithFields(fields).WithError(err).Error("failed to mark increment new event retry count")
			return err
		}
		return err
	}
	log.WithFields(fields).Trace("successfully send new event")
	return nil
}

func (sw SeahorseWorker) ConsumeFailedEvent(event seahorseDb.GetFailedNewEventsForRetrialRow) error {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.worker", "microservice": "swiftbon.seahorse.worker", "function": "ConsumeFailedEvent", "application": "Infra", "consumer_message_queue_id": event.ID, "consumer_group": event.ConsumerGroupName, "topic": event.ConsumerTopicName}
	value, _ := json.Marshal(event)
	log.WithFields(fields).Debug(fmt.Sprintf("ConsumeFailedEvent received: %s ", value))
	err := sw.webAPI.SendConsumerEvent(&models.ConsumerEvents{
		ID:        event.ID.Bytes,
		TopicName: event.ConsumerTopicName,
		Message:   event.Message,
		Server:    event.ServerAddress,
	}, fields)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("failed to send message to consumer")
		err = sw.repo.IncrementNewMessageRetryCount(context.Background(), event.ID)
		if err != nil {
			log.WithFields(fields).WithError(err).Error("failed to increment failed event retry count")
			return err
		}
		return err
	}
	err = sw.repo.MarkMessageAsSent(context.Background(), event.ID)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("failed to mark event as sent")
		err = sw.repo.IncrementNewMessageRetryCount(context.Background(), event.ID)
		if err != nil {
			log.WithFields(fields).WithError(err).Error("failed to increment failed event retry count")
			return err
		}
		return err
	}
	log.WithFields(fields).Trace("successfully sent failed event")
	return nil
}
func (sw SeahorseWorker) ConsumeUnprocessedEvent(event seahorseDb.GetUnprocessedEventsRow) error {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.worker", "microservice": "swiftbon.seahorse.worker", "function": "ConsumeUnprocessedEvent", "application": "Infra", "consumer_message_queue_id": event.ID, "consumer_group": event.ConsumerGroupName, "topic": event.ConsumerTopicName}
	value, _ := json.Marshal(event)
	log.WithFields(fields).Debug(fmt.Sprintf("ConsumeUnprocessedEvent received: %s ", value))
	err := sw.webAPI.SendConsumerEvent(&models.ConsumerEvents{
		ID:        event.ID.Bytes,
		TopicName: event.ConsumerTopicName,
		Message:   event.Message,
		Server:    event.ServerAddress,
	}, fields)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("failed to send message to consumer")
		err = sw.repo.IncrementProcessedMessageRetryCount(context.Background(), event.ID)
		if err != nil {
			log.WithFields(fields).WithError(err).Error("failed to increment unprocessed event retry count")
			return err
		}
		return err
	}
	err = sw.repo.MarkMessageAsSent(context.Background(), event.ID)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("failed to mark event as sent")
		return err
	}
	log.WithFields(fields).Trace("successfully sent unprocessed event")
	return nil
}

func (sw SeahorseWorker) ConsumeFailedUnprocessedEvent(event seahorseDb.GetUnprocessedEventsForRetrialRow) error {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.worker", "microservice": "swiftbon.seahorse.worker", "function": "ConsumeFailedUnprocessedEvent", "application": "Infra", "consumer_message_queue_id": event.ID, "consumer_group": event.ConsumerGroupName, "topic": event.ConsumerTopicName}
	value, _ := json.Marshal(event)
	log.WithFields(fields).Debug(fmt.Sprintf("ConsumeFailedUnprocessedEvent received: %s ", value))
	err := sw.webAPI.SendConsumerEvent(&models.ConsumerEvents{
		ID:        event.ID.Bytes,
		TopicName: event.ConsumerTopicName,
		Message:   event.Message,
		Server:    event.ServerAddress,
	}, fields)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("failed to send message to consumer")
		err = sw.repo.IncrementProcessedMessageRetryCount(context.Background(), event.ID)
		if err != nil {
			log.WithFields(fields).WithError(err).Error("failed to increment failed unprocessed message retry count")
			return err
		}
		return err
	}
	err = sw.repo.MarkMessageAsSent(context.Background(), event.ID)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("failed to mark failed unprocessed event as sent")

	}
	log.WithFields(fields).Trace("successfully sent failed unprocessed events")
	return nil
}
