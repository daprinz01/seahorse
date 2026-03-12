package grpcserver

import (
	"fmt"
	"net"
	"time"
)

// Option -.
type Option func(*Server)

// Port -.
func Port(port int) Option {
	return func(s *Server) {

		s.listener, _ = net.Listen("tcp", fmt.Sprintf(":%d", port))
	}
}

// ShutdownTimeout -.
func ShutdownTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.shutdownTimeout = timeout
	}
}
