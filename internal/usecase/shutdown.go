package usecase

import (
	"context"
	"fmt"

	log "github.com/sirupsen/logrus"
)

func (uc *SeahorseUseCase) ShutdownConsumer(cxt context.Context, consumerGroupName string) error {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "ShutdownConsumer", "application": "Infra", "consumer_group": consumerGroupName}
	log.WithFields(fields).Info("shutdown consumer request received...")
	consumerGroup, err := uc.repo.GetConsumerGroupByName(cxt, consumerGroupName)
	if err != nil {
		log.WithFields(fields).WithError(err).Error("error occured while trying to fetch consumer group")
		return err
	}
	consumerGroup.ConsumersCount--
	if consumerGroup.ConsumersCount > 0 {
		err := uc.repo.ReduceConsumerGroupCount(cxt, consumerGroup.ID)
		if err != nil {
			log.WithFields(fields).WithError(err).Error(fmt.Sprintf("error occured while decrementing the number of listening consumers for consumer group: %s", consumerGroupName))
			return err
		}
		return nil
	} else if consumerGroup.ConsumersCount == 0 {
		err := uc.repo.ReduceConsumerGroupCount(cxt, consumerGroup.ID)
		if err != nil {
			log.WithFields(fields).WithError(err).Error(fmt.Sprintf("error occured while decrementing the number of listening consumers for consumer group: %s", consumerGroupName))
			return err
		}
		err = uc.repo.DeleteAvailableConsumerByGroupId(cxt, consumerGroup.ID)
		if err != nil {
			log.WithFields(fields).WithError(err).Error(fmt.Sprintf("error occured while deleting consumer group: %s from the list of available consumers", consumerGroupName))
			return err
		}
		return nil
	} else {
		log.WithFields(fields).WithError(err).Error(fmt.Sprintf("no consumers are available for consumer group %s but a shutdown call was recieved", consumerGroupName))
		return fmt.Errorf("no consumers are available for consumer group %s but a shutdown call was recieved", consumerGroupName)
	}
}
