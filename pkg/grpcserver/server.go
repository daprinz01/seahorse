package grpcserver

import (
	"flag"
	"net"
	"time"

	log "github.com/sirupsen/logrus"
	grpc "google.golang.org/grpc"
)

const (
	_defaultReadTimeout     = 120 * time.Second
	_defaultWriteTimeout    = 120 * time.Second
	_defaultAddr            = ":8093"
	_defaultShutdownTimeout = 120 * time.Second
)

// Server -.
type Server struct {
	server          *grpc.Server
	notify          chan error
	shutdownTimeout time.Duration
	listener        net.Listener
}

// New -.
func New(handler *grpc.Server, opts ...Option) *Server {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "gRPC.New", "application": "Infra"}

	flag.Parse()
	s := &Server{
		server:          handler,
		notify:          make(chan error, 1),
		shutdownTimeout: _defaultShutdownTimeout,
	}
	// Custom options
	for _, opt := range opts {
		opt(s)
	}
	s.start(fields)
	return s
}
func (s *Server) start(fields log.Fields) {

	go func(fields log.Fields) {
		log.WithFields(fields).Info("Starting grpc Server...")
		s.notify <- s.server.Serve(s.listener)
		close(s.notify)
	}(fields)
}

// Notify -.
func (s *Server) Notify() <-chan error {
	return s.notify
}

// Shutdown -.
func (s *Server) Shutdown(fields log.Fields) {
	log.WithFields(fields).Info("Shutting down grpc server...")
	s.server.GracefulStop()
}
