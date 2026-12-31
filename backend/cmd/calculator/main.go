package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/dfiallo35/sezzle-calculator/backend/internal/calculator"
)

func main() {
	address := os.Getenv("CALCULATOR_ADDR")
	if address == "" {
		address = "127.0.0.1:8081"
	}
	server := &http.Server{
		Addr:              address,
		Handler:           calculator.NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Calculator service listening on %s", address)
	log.Fatal(server.ListenAndServe())
}
