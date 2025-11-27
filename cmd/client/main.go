package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	DefaultMasterAddr = "http://localhost:8000"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "submit":
		if len(os.Args) < 3 {
			fmt.Println("Usage: client submit <job-file.json>")
			os.Exit(1)
		}
		submitJob(os.Args[2])

	case "status":
		if len(os.Args) < 3 {
			fmt.Println("Usage: client status <job-id>")
			os.Exit(1)
		}
		getJobStatus(os.Args[2])

	case "results":
		if len(os.Args) < 3 {
			fmt.Println("Usage: client results <job-id>")
			os.Exit(1)
		}
		getJobResults(os.Args[2])

	case "list":
		listJobs()

	case "workers":
		listWorkers()

	case "metrics":
		getMetrics()

	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Batch DAG Engine Client")
	fmt.Println("\nUsage:")
	fmt.Println("  client submit <job-file.json>  - Submit a new job")
	fmt.Println("  client status <job-id>         - Get job status")
	fmt.Println("  client results <job-id>        - Get job results")
	fmt.Println("  client list                    - List all jobs")
	fmt.Println("  client workers                 - List all workers")
	fmt.Println("  client metrics                 - Get system metrics")
}

func submitJob(jobFile string) {
	// Leer archivo de job
	data, err := os.ReadFile(jobFile)
	if err != nil {
		fmt.Printf("Error reading job file: %v\n", err)
		os.Exit(1)
	}

	// Enviar a master
	url := fmt.Sprintf("%s/api/v1/jobs", DefaultMasterAddr)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		fmt.Printf("Error submitting job: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Error: %s\n", string(body))
		os.Exit(1)
	}

	var job map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&job)

	fmt.Printf("✓ Job submitted successfully!\n")
	fmt.Printf("  Job ID: %s\n", job["id"])
	fmt.Printf("  Name: %s\n", job["name"])
	fmt.Printf("  Status: %s\n", job["status"])
}

func getJobStatus(jobID string) {
	url := fmt.Sprintf("%s/api/v1/jobs/%s", DefaultMasterAddr, jobID)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error getting job status: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Job not found\n")
		os.Exit(1)
	}

	var job map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&job)

	fmt.Printf("Job Status\n")
	fmt.Printf("══════════════════════════════════════\n")
	fmt.Printf("  ID:       %s\n", job["id"])
	fmt.Printf("  Name:     %s\n", job["name"])
	fmt.Printf("  Status:   %s\n", job["status"])
	fmt.Printf("  Progress: %.1f%%\n", job["progress"])

	if job["error"] != nil && job["error"] != "" {
		fmt.Printf("  Error:    %s\n", job["error"])
	}

	// Monitorear hasta completar
	status := job["status"].(string)
	if status == "RUNNING" || status == "ACCEPTED" {
		fmt.Println("\n⏳ Waiting for job to complete...")
		monitorJob(jobID)
	}
}

func monitorJob(jobID string) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		url := fmt.Sprintf("%s/api/v1/jobs/%s", DefaultMasterAddr, jobID)
		resp, err := http.Get(url)
		if err != nil {
			continue
		}

		var job map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&job)
		resp.Body.Close()

		status := job["status"].(string)
		progress := job["progress"].(float64)

		fmt.Printf("\rProgress: %.1f%% [%s]", progress, status)

		if status == "SUCCEEDED" {
			fmt.Println("\n✓ Job completed successfully!")
			return
		} else if status == "FAILED" {
			fmt.Printf("\n✗ Job failed: %s\n", job["error"])
			return
		}
	}
}

func getJobResults(jobID string) {
	url := fmt.Sprintf("%s/api/v1/jobs/%s/results", DefaultMasterAddr, jobID)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error getting results: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Error: %s\n", string(body))
		os.Exit(1)
	}

	var results map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&results)

	fmt.Printf("Job Results\n")
	fmt.Printf("══════════════════════════════════════\n")
	fmt.Printf("  Job ID: %s\n", results["job_id"])
	fmt.Printf("  Path:   %s\n", results["path"])
	fmt.Println("\nResult files:")

	if files, ok := results["results"].([]interface{}); ok {
		for _, file := range files {
			fmt.Printf("  - %s\n", file)
		}
	}
}

func listJobs() {
	url := fmt.Sprintf("%s/api/v1/jobs", DefaultMasterAddr)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error listing jobs: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var jobs []map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&jobs)

	fmt.Printf("Jobs (%d total)\n", len(jobs))
	fmt.Printf("══════════════════════════════════════════════════════════════\n")

	for _, job := range jobs {
		fmt.Printf("  [%s] %s - %s (%.1f%%)\n",
			job["id"],
			job["name"],
			job["status"],
			job["progress"])
	}
}

func listWorkers() {
	url := fmt.Sprintf("%s/api/v1/workers", DefaultMasterAddr)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error listing workers: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var workers []map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&workers)

	fmt.Printf("Workers (%d total)\n", len(workers))
	fmt.Printf("══════════════════════════════════════════════════════════════\n")

	for _, worker := range workers {
		fmt.Printf("  [%s] %s - %s (Active: %v)\n",
			worker["id"],
			worker["address"],
			worker["status"],
			worker["active_tasks"])
	}
}

func getMetrics() {
	url := fmt.Sprintf("%s/api/v1/metrics", DefaultMasterAddr)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error getting metrics: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var metrics map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&metrics)

	fmt.Println("System Metrics")
	fmt.Println("══════════════════════════════════════")

	data, _ := json.MarshalIndent(metrics, "", "  ")
	fmt.Println(string(data))
}
