// Package app configures and runs application.
package app

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"

	"persianblack.com/seahorse/config"
	seahorseGRPC "persianblack.com/seahorse/internal/controller/grpc"
	v1 "persianblack.com/seahorse/internal/controller/http/v1"

	_ "github.com/lib/pq"
	customMiddleware "persianblack.com/seahorse/internal/middleware"
	"persianblack.com/seahorse/internal/usecase"
	"persianblack.com/seahorse/internal/usecase/repo"
	"persianblack.com/seahorse/internal/usecase/webapi"
	"persianblack.com/seahorse/pkg/grpcserver"
	"persianblack.com/seahorse/pkg/httpserver"
	"persianblack.com/seahorse/pkg/logger"
	"persianblack.com/seahorse/pkg/postgres"
)

// Run creates objects via constructors.
func Run(cfg *config.Config) {
	logger.New(cfg.Log)
	fields := log.Fields{"microservice": "swiftbon.account.service", "function": "Run"}
	// Repository
	pg, err := postgres.New(cfg, postgres.MaxPoolSize(cfg.PG.PoolMax))
	if err != nil {
		log.WithFields(fields).WithError(err).Fatal(fmt.Errorf("app - Run - postgres.New: %w", err))
	}
	defer pg.Close()

	// Use case
	SeahorseUseCase := usecase.New(
		repo.New(pg),
		pg.Db,
		webapi.New(cfg),
	)

	customMiddleware := customMiddleware.New(cfg)

	// gRPC Server
	s := grpc.NewServer()
	seahorseGRPC.NewGRPCRouter(s, SeahorseUseCase, *cfg)
	grpcServer := grpcserver.New(s, grpcserver.Port(cfg.GRPC.Port))

	// Echo Server
	e := echo.New()
	v1.EchoNewRouter(e, SeahorseUseCase, *customMiddleware)
	httpServer := httpserver.New(e, httpserver.Port(cfg.HTTP.Port))

	// Waiting signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		log.WithFields(fields).Info("app - Run - signal: " + s.String())
	case err = <-httpServer.Notify():
		log.WithFields(fields).WithError(err).Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	case err = <-grpcServer.Notify():
		log.WithFields(fields).WithError(err).Error(fmt.Errorf("app - Run - grpcServer.Notify: %w", err))
	}

	// Shutdown
	err = httpServer.Shutdown(fields)
	if err != nil {
		log.WithFields(fields).WithError(err).Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}

	grpcServer.Shutdown(fields)
}
