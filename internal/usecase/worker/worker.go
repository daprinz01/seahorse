package worker

import (
	"persianblack.com/seahorse/config"
	seahorseDb "persianblack.com/seahorse/internal/usecase/repo/seahorse"
	"persianblack.com/seahorse/internal/usecase/webapi/apis"
	"persianblack.com/seahorse/pkg/postgres"
)

// -.
type SeahorseWorker struct {
	repo   *seahorseDb.Queries
	pg     *postgres.Postgres
	webAPI apis.SeahorseWebApi
	config *config.Worker
}

// New -.
func New(r *seahorseDb.Queries, pg *postgres.Postgres, w apis.SeahorseWebApi, config *config.Worker) *SeahorseWorker {
	return &SeahorseWorker{
		repo:   r,
		pg:     pg,
		webAPI: w,
		config: config,
	}
}
