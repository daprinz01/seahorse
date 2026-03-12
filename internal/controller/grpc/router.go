package grpc

import (
	"google.golang.org/grpc"
	"persianblack.com/seahorse/config"
	"persianblack.com/seahorse/internal/usecase"
)

// NewGRPCRouter -.
func NewGRPCRouter(s *grpc.Server, u usecase.Seahorse, config config.Config) {
	newSeahorseRoutes(s, u, config)
}
