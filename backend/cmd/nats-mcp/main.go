package main

import (
	"errors"
	"log"
	"net/http"
	"os"

	"opsseek/backend/mcpserver/nats/server"
)

func main() {
	cfg := server.ConfigFromEnv()
	cfg.Logger = log.New(os.Stdout, "", 0)
	handler, err := server.New(cfg)
	if err != nil {
		cfg.Logger.Printf("[ERROR] build NATS MCP server: %v", err)
		os.Exit(1)
	}
	if err = http.ListenAndServe(cfg.Address, handler); err != nil && !errors.Is(err, http.ErrServerClosed) {
		cfg.Logger.Printf("[ERROR] NATS MCP server stopped: %v", err)
		os.Exit(1)
	}
}
