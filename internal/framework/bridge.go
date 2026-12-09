// Package framework exposes the application entry points and registers built-in modules.
package framework

import (
	_ "github.com/gatralaya/framework/internal/framework/builtins"
	core "github.com/gatralaya/framework/internal/framework/core"
)

// Config contains server configuration.
type Config = core.Config

// Default returns the server configuration from environment variables.
func Default() Config {
	return core.Default()
}

// Run starts the configured Gatra server.
func Run(cfg Config) error {
	return core.Run(cfg)
}
