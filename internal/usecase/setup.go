package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	log "github.com/sirupsen/logrus"
	"persianblack.com/seahorse/internal/models"
	seahorseDb "persianblack.com/seahorse/internal/usecase/repo/seahorse"
)

func (uc *SeahorseUseCase) RegisterConsumer(cxt context.Context, request *models.RegisterConsumerRequest) error {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "RegisterConsumer", "application": "Infra", "consumer_group": request.ConsumerGroup}
	log.WithFields(fields).Info("register consumer request received...")

	//check if consumer group already exists then register the new consumer
	consumerGroup, err := uc.repo.GetConsumerGroupByName(cxt, request.ConsumerGroup)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return uc.registerNewConsumerGroup(request, fields)
		}
		return err
	}
	//else update the number of consumers on the consumer group
	return uc.updateExistingConsumerGroup(cxt, consumerGroup.ID.Bytes, request, fields)
}
func (uc *SeahorseUseCase) updateExistingConsumerGroup(cxt context.Context, consumerGroupID uuid.UUID, request *models.RegisterConsumerRequest, fields log.Fields) error {
	log.WithFields(fields).Info(fmt.Sprintf("updating the count of existing consumer group: %s", request.ConsumerGroup))
	err := uc.repo.IncreaseConsumerGroupCount(cxt, pgtype.UUID{Bytes: consumerGroupID, Valid: true})
	if err != nil {
		log.WithFields(fields).WithError(err).Error(fmt.Sprintf("error occured while incrementing the number of listening consumers for consumer group: %s", request.ConsumerGroup))
		return err
	}
	//remove all the topics this consumer group was listenging to and update the list again with the new topics
	_ = uc.repo.DeleteAvailableConsumerByGroupId(cxt, pgtype.UUID{Bytes: consumerGroupID, Valid: true})

	go uc.registerTopics(consumerGroupID, request.Topics, fields)
	return nil
}
func (uc *SeahorseUseCase) registerNewConsumerGroup(request *models.RegisterConsumerRequest, fields log.Fields) error {
	log.WithFields(fields).Info("Registering new consumer group")
	id, err := uc.repo.AddConsumerGroup(context.Background(), seahorseDb.AddConsumerGroupParams{
		ConsumerGroupName: request.ConsumerGroup,
		ServerAddress:     request.Server,
	})
	if err != nil {
		log.WithFields(fields).WithField("function.method", "RegisterNewConsumerGroup").WithError(err).Error("Error occured while creating consumer group")
		return err
	}
	go uc.registerTopics(id.Bytes, request.Topics, fields)
	return nil
}
func (uc *SeahorseUseCase) registerTopics(consumerGroupID uuid.UUID, topics []models.ConsumerTopic, fields log.Fields) {
	for _, topic := range topics {
		//check if topic already exists
		log.WithFields(fields).Info(fmt.Sprintf("checking topic: %s", topic.Name))
		dbTopic, err := uc.repo.GetConsumerTopicByName(context.Background(), topic.Name)
		if err != nil {
			if strings.Contains(err.Error(), "no rows") {
				log.WithFields(fields).Info(fmt.Sprintf("creating topics new topic: %s", topic.Name))
				dbTopic.ID, err = uc.repo.AddConsumerTopic(context.Background(), topic.Name)
				if err != nil {
					log.WithFields(fields).WithError(err).Error(fmt.Sprintf("Error occured while trying to create topic: %s", topic.Name))
					continue
				}
				go uc.registerAvailableConsumers(consumerGroupID, dbTopic.ID.Bytes, topic.TTL, fields)
				continue
			}
			log.WithFields(fields).WithError(err).Error("unhandled exception occured while trying to get consumer topic by name")
		} else {
			go uc.registerAvailableConsumers(consumerGroupID, dbTopic.ID.Bytes, topic.TTL, fields)
		}

	}
}
func (uc *SeahorseUseCase) registerAvailableConsumers(consumerGroupID, topicID uuid.UUID, ttl int32, fields log.Fields) {
	availableConsumer, err := uc.repo.GetAvailableConsumerByTopicId(context.Background(), seahorseDb.GetAvailableConsumerByTopicIdParams{
		ConsumerTopicID: pgtype.UUID{Bytes: topicID, Valid: true},
		ConsumerGroupID: pgtype.UUID{Bytes: consumerGroupID, Valid: true},
	})
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			availableConsumer.ID, err = uc.repo.AddAvailableConsumer(context.Background(), seahorseDb.AddAvailableConsumerParams{
				ConsumerGroupID: pgtype.UUID{Bytes: consumerGroupID, Valid: true},
				ConsumerTopicID: pgtype.UUID{Bytes: topicID, Valid: true},
				Ttl:             ttl,
			})
			if err != nil {
				log.WithFields(fields).WithError(err).Error(fmt.Sprintf("error occured while trying to register consumer group: %s as a consumer for topic %s", consumerGroupID, topicID))
				return
			}
			go uc.logMessagesToBeSentToConsumers(availableConsumer.ID.Bytes, topicID, consumerGroupID, ttl, fields)
			return
		}
		log.WithFields(fields).WithError(err).Error(fmt.Sprintf("unhandled error occured while trying to fetch consumer group: %s as a consumer for topic %s", consumerGroupID, topicID))
	} else {
		go uc.logMessagesToBeSentToConsumers(availableConsumer.ID.Bytes, topicID, consumerGroupID, ttl, fields)
	}
}
func (uc *SeahorseUseCase) logMessagesToBeSentToConsumers(availableConsumerID, topicID, groupID uuid.UUID, ttl int32, fields log.Fields) {
	//Pick all the existing messages for that topic and add to the consumer messages queue
	existingMessages, err := uc.repo.GetConsumerMessagesByTopicID(context.Background(), seahorseDb.GetConsumerMessagesByTopicIDParams{
		ConsumerTopicID: pgtype.UUID{Bytes: topicID, Valid: true},
		CreatedAt:       pgtype.Timestamptz{Time: time.Now().Add(time.Duration(ttl*-1) * time.Second), Valid: true},
		ConsumerGroupID: pgtype.UUID{Bytes: groupID, Valid: true},
	})
	if err != nil {
		log.WithFields(fields).WithError(err).Error(fmt.Sprintf("error occured while trying to fetch existing messages for consumer group: %s on topic: %s", availableConsumerID, topicID))
		return
	}
	for _, message := range existingMessages {
		_, err := uc.repo.AddMessageToProcessingQueue(context.Background(), seahorseDb.AddMessageToProcessingQueueParams{
			AvailableConsumerID: pgtype.UUID{Bytes: availableConsumerID, Valid: true},
			ConsumerMessageID:   message.ID,
		})
		if err != nil {
			if strings.Contains(err.Error(), "uc_available_consumer_id_consumer_message_id") {
				log.WithFields(fields).WithError(err).Info(fmt.Sprintf("consumer group: %s already profiled to listen to message: %x", availableConsumerID, message.ID.Bytes))
				continue
			}
			log.WithFields(fields).WithError(err).Error(fmt.Sprintf("error occured while trying to add message: %s for consumer group: %s on topic: %s to processing queue", message.Message, availableConsumerID, topicID))
		}
	}
}
