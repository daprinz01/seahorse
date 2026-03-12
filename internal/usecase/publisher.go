package usecase

import (
	"context"
	"fmt"

	log "github.com/sirupsen/logrus"
	"persianblack.com/seahorse/internal/models"
	seahorseDb "persianblack.com/seahorse/internal/usecase/repo/seahorse"
)

func (uc *SeahorseUseCase) HandlePublisher(cxt context.Context, request *models.PublishRequest) error {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "HandlePublisher", "application": "Infra", "consumer_topic": request.Topic}
	log.WithFields(fields).Info("publish request received...")
	consumerTopic, err := uc.repo.GetConsumerTopicByName(cxt, request.Topic)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("error occured while getting consumer topic")
		return fmt.Errorf("failed to find consumer topic: %s", err.Error())
	}
	//write the message to consumer messages
	messageId, err := uc.repo.AddConsumerMessage(cxt, seahorseDb.AddConsumerMessageParams{
		ConsumerTopicID: consumerTopic.ID,
		Message:         request.Message,
	})
	if err != nil {
		log.WithFields(fields).WithError(err).Error("error occured while logging consumer message")
		return fmt.Errorf("failed to write message to consumer message: %s", err.Error())
	}
	//get available consumers for topic
	availableConsumers, err := uc.repo.GetAvailableConsumers(cxt, request.Topic)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("error occured while getting consumer topic")
		return fmt.Errorf("failed to find available consumers for topic: %s. the message would be logged for furture consumers", err.Error())
	}
	for _, consumer := range availableConsumers {
		_, err := uc.repo.AddMessageToProcessingQueue(cxt, seahorseDb.AddMessageToProcessingQueueParams{
			AvailableConsumerID: consumer.ID,
			ConsumerMessageID:   messageId,
		})
		if err != nil {
			log.WithFields(fields).WithError(err).Error(fmt.Sprintf("failed to log message in processing queue for consumer group: %s on topic: %s", consumer.ConsumerGroupName, consumer.ConsumerTopicName))
		}
	}
	log.WithFields(fields).Info(fmt.Sprintf("successfully published message for topic: %s", request.Topic))
	return nil
}
