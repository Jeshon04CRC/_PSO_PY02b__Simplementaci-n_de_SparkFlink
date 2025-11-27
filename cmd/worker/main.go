package main

import (
	"batch-dag-engine/internal/executor"
	"flag"
	"log"
)

func main() {
	id := flag.String("id", "worker-1", "Worker ID")
	master := flag.String("master", "http://localhost:8000", "Master address")
	port := flag.Int("port", 8001, "Worker port")
	poolSize := flag.Int("pool", 4, "Worker pool size")
	flag.Parse()

	worker := executor.NewWorker(*id, *master, *port, *poolSize)

	log.Printf("Starting worker %s on port %d...\n", *id, *port)

	if err := worker.Start(); err != nil {
		log.Fatalf("Worker failed: %v", err)
	}
}
