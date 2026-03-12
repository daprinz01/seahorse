package repo

import (
	"github.com/jackc/pgx/v5"
	seahorseDb "persianblack.com/seahorse/internal/usecase/repo/seahorse"
	"persianblack.com/seahorse/pkg/postgres"
)

// New -.
func New(pg *postgres.Postgres) *seahorseDb.Queries {
	return pg.Queries
}

// NewWithTx -.
func NewWithTx(pg *postgres.Postgres, tx pgx.Tx) *seahorseDb.Queries {
	return pg.Queries.WithTx(tx)
}
