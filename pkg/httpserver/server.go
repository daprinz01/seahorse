// Package httpserver implements HTTP server.
package httpserver

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"
)

const (
	_defaultReadTimeout     = 10 * time.Second
	_defaultWriteTimeout    = 10 * time.Second
	_defaultAddr            = ":8083"
	_defaultShutdownTimeout = 10 * time.Second
)

// Server -.
type Server struct {
	server          *http.Server
	notify          chan error
	shutdownTimeout time.Duration
	handler         *echo.Echo
}

// New -.
func New(handler *echo.Echo, opts ...Option) *Server {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "echoHttp.New", "application": "Infra"}
	httpServer := &http.Server{

		Addr:         _defaultAddr,
		ReadTimeout:  _defaultReadTimeout,
		WriteTimeout: _defaultWriteTimeout,
	}
	s := &Server{
		server:          httpServer,
		notify:          make(chan error, 1),
		shutdownTimeout: _defaultShutdownTimeout,
	}
	// Custom options
	for _, opt := range opts {
		opt(s)
	}
	s.handler = handler
	s.start(fields)
	return s
}
func (s *Server) start(fields log.Fields) {

	go func(fields log.Fields) {
		log.WithFields(fields).Info("Starting Server...")
		s.notify <- s.handler.StartServer(s.server)
		close(s.notify)
	}(fields)
}

// Notify -.
func (s *Server) Notify() <-chan error {
	return s.notify
}

// Shutdown -.
func (s *Server) Shutdown(fields log.Fields) error {
	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()
	log.WithFields(fields).Info("Shutting down...")
	return s.server.Shutdown(ctx)
}
