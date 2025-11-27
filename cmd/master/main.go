package main

import (
	"batch-dag-engine/internal/coordinator"
	"flag"
	"log"
)

func main() {
	port := flag.Int("port", 8000, "Master port")
	flag.Parse()

	master := coordinator.NewMaster(*port)

	log.Printf("Starting master on port %d...\n", *port)

	if err := master.Start(); err != nil {
		log.Fatalf("Master failed: %v", err)
	}
}
