package usecase

import (
	"github.com/jackc/pgx/v5/pgxpool"
	seahorseDb "persianblack.com/seahorse/internal/usecase/repo/seahorse"
	"persianblack.com/seahorse/internal/usecase/webapi/apis"
)

// -.
type SeahorseUseCase struct {
	repo   *seahorseDb.Queries
	db     *pgxpool.Pool
	webAPI apis.SeahorseWebApi
}

// New -.
func New(r *seahorseDb.Queries, d *pgxpool.Pool, w apis.SeahorseWebApi) *SeahorseUseCase {
	return &SeahorseUseCase{
		repo:   r,
		db:     d,
		webAPI: w,
	}
}
