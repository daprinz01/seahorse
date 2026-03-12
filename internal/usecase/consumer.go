package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	log "github.com/sirupsen/logrus"
	seahorseDb "persianblack.com/seahorse/internal/usecase/repo/seahorse"
)

func (uc *SeahorseUseCase) AcknowledgeMessageAsProcessed(cxt context.Context, queueId uuid.UUID) error {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "MarkMessageAsProcessed", "application": "Infra", "consumer_message_queue_id": queueId}
	log.WithFields(fields).Info("acknowledging message as processed...")
	message, err := uc.repo.GetConsumerProcessingQueue(cxt, pgtype.UUID{Bytes: queueId, Valid: true})
	if err != nil {
		log.WithFields(fields).WithError(err).Error("error occured while fetching message from queue")
	}
	_, err = uc.repo.GetProcessedEventByMessageId(cxt, seahorseDb.GetProcessedEventByMessageIdParams{
		ConsumerGroupID:   message.GroupID,
		ConsumerMessageID: message.MessageID,
	})
	if err != nil {
		_, err = uc.repo.AddProcessedEvent(cxt, seahorseDb.AddProcessedEventParams{
			ConsumerGroupID:   message.GroupID,
			ConsumerMessageID: message.MessageID,
		})
		if err != nil {
			log.WithFields(fields).WithError(err).Error("error occured while acknowledging message as processed")
		}
	}
	err = uc.repo.MarkMessageAsProcessed(cxt, message.ID)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("error occured while marking a message as processed")
		return nil
	}
	log.WithFields(fields).Info("successfully acknowledged message")
	return err
}
