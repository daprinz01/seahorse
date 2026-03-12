package webapi

import (
	"persianblack.com/seahorse/config"
)

// SeahorseWebApi -.
type SeahorseWebApi struct {
	config *config.Config
}

// New -.
func New(cfg *config.Config) *SeahorseWebApi {
	return &SeahorseWebApi{
		config: cfg,
	}
}
