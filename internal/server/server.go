package server

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"time"
)

func Env(name, fallback string) string {
	return cmp.Or(os.Getenv(name), fallback)
}

func Run(name, addr string, handler http.Handler) {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      25 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("%s listening on %s", name, addr)
	log.Fatal(srv.ListenAndServe())
}
