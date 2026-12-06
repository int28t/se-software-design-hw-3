package main

import (
	"net/http"
	"time"

	"se-software-design-hw-3/internal/gateway"
	"se-software-design-hw-3/internal/server"
)

func main() {
	handler := gateway.New(
		server.Env("STORE_URL", "http://127.0.0.1:8081"),
		server.Env("ANALYZE_URL", "http://127.0.0.1:8082"),
		&http.Client{Timeout: 2 * time.Second},
		&http.Client{Timeout: 5 * time.Second},
	)
	server.Run("gateway", server.Env("ADDR", "127.0.0.1:8080"), handler)
}
