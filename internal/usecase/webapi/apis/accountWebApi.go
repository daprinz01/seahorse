package apis

import (
	log "github.com/sirupsen/logrus"
	"persianblack.com/seahorse/internal/models"
)

//go:generate mockgen -source=accountWebApi.go -destination=./mocks_test.go -package=usecase_test

type (
	// SeahorseWebApi -.
	SeahorseWebApi interface {
		SendConsumerEvent(request *models.ConsumerEvents, fields log.Fields) error
	}
)
