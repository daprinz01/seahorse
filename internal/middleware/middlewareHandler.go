package middleware

import "persianblack.com/seahorse/config"

// MiddlewareHandler -.
type MiddlewareHandler struct {
	config *config.Config
}

// New -.
func New(config *config.Config) *MiddlewareHandler {
	return &MiddlewareHandler{config: config}
}
