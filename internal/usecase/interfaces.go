// Package usecase implements application business logic. Each logic group in own file.
package usecase

import (
	"context"

	"github.com/google/uuid"
	"persianblack.com/seahorse/internal/models"
)

//go:generate mockgen -source=interfaces.go -destination=./mocks_test.go -package=usecase_test

type (
	// Seahorse -.
	Seahorse interface {
		RegisterConsumer(cxt context.Context, request *models.RegisterConsumerRequest) error
		ShutdownConsumer(cxt context.Context, consumerGroupName string) error
		HandlePublisher(cxt context.Context, request *models.PublishRequest) error
		AcknowledgeMessageAsProcessed(cxt context.Context, queueId uuid.UUID) error
	}

	// Producer -
	Producer interface {
		SendMessage(topic, message string) error
	}
	Consumer interface {
		SendSMS(*models.SendSmsRequest) error
		SendEmail(*models.SendEmailRequest) error
	}
)
