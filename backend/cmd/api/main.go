package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/dfiallo35/sezzle-calculator/backend/internal/api"
)

func main() {
	address := os.Getenv("API_ADDR")
	if address == "" {
		address = ":8080"
	}
	calculatorURL := os.Getenv("CALCULATOR_SERVICE_URL")
	if calculatorURL == "" {
		calculatorURL = "http://127.0.0.1:8081"
	}
	calculator, err := api.NewCalculatorClient(calculatorURL, 2*time.Second)
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              address,
		Handler:           api.NewHandler(calculator),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Public API listening on %s", address)
	log.Fatal(server.ListenAndServe())
}
