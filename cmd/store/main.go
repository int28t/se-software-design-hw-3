package main

import (
	"log"

	"se-software-design-hw-3/internal/server"
	"se-software-design-hw-3/internal/store"
)

func main() {
	handler, err := store.New(server.Env("STORE_DIR", "data/artifacts"))
	if err != nil {
		log.Fatal(err)
	}
	server.Run("store", server.Env("ADDR", "127.0.0.1:8081"), handler)
}
