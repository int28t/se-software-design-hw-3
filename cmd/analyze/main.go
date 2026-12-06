package main

import (
	"log"
	"net/http"
	"time"

	"se-software-design-hw-3/internal/analyze"
	"se-software-design-hw-3/internal/server"
)

func main() {
	handler, err := analyze.New(
		server.Env("REPORT_DIR", "data/reports"),
		server.Env("STORE_URL", "http://127.0.0.1:8081"),
		&http.Client{Timeout: 2 * time.Second},
	)
	if err != nil {
		log.Fatal(err)
	}
	server.Run("analyze", server.Env("ADDR", "127.0.0.1:8082"), handler)
}
