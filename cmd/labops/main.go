package main

import (
	"example.com/lab-calibration-ops/internal/httpapi"
	"example.com/lab-calibration-ops/internal/service"
	"log"
	"net/http"
	"os"
)

func main() {
	address := os.Getenv("LABOPS_ADDR")
	if address == "" {
		address = ":8086"
	}
	lab := service.NewSeededLaboratory()
	server := httpapi.New(lab)
	log.Printf("lab calibration operations service listening on %s", address)
	if err := http.ListenAndServe(address, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
