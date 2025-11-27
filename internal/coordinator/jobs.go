package coordinator

import (
	"batch-dag-engine/internal/models"
	"batch-dag-engine/internal/scheduler"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// SubmitJob maneja la creación de nuevos jobs
func (m *Master) SubmitJob(w http.ResponseWriter, r *http.Request) {
	var job models.Job
	if err := json.NewDecoder(r.Body).Decode(&job); err != nil {
		http.Error(w, fmt.Sprintf("invalid job definition: %v", err), http.StatusBadRequest)
		return
	}

	// Validar DAG
	if err := scheduler.ValidateDAG(job.DAG); err != nil {
		http.Error(w, fmt.Sprintf("invalid DAG: %v", err), http.StatusBadRequest)
		return
	}

	// Generar ID y establecer estado
	job.ID = uuid.New().String()
	job.Status = models.JobStatusAccepted
	job.CreatedAt = time.Now()
	job.Progress = 0

	if job.Parallelism == 0 {
		job.Parallelism = 4 // Default
	}

	// Almacenar job
	m.jobsMu.Lock()
	m.jobs[job.ID] = &job
	m.jobsMu.Unlock()

	m.logger.WithFields(logrus.Fields{
		"job_id": job.ID,
		"name":   job.Name,
	}).Info("Job submitted")

	// Iniciar ejecución en goroutine
	go m.executeJob(&job)

	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}

// GetJobStatus obtiene el estado de un job
func (m *Master) GetJobStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID := vars["id"]

	m.jobsMu.RLock()
	job, exists := m.jobs[jobID]
	m.jobsMu.RUnlock()

	if !exists {
		http.Error(w, "job not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}

// GetJobResults obtiene los resultados de un job
func (m *Master) GetJobResults(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID := vars["id"]

	m.jobsMu.RLock()
	job, exists := m.jobs[jobID]
	m.jobsMu.RUnlock()

	if !exists {
		http.Error(w, "job not found", http.StatusNotFound)
		return
	}

	if job.Status != models.JobStatusSucceeded {
		http.Error(w, "job not completed successfully", http.StatusBadRequest)
		return
	}

	results, err := m.resultStore.ListResults(jobID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"job_id":  jobID,
		"results": results,
		"path":    m.resultStore.GetResultPath(jobID),
	})
}

// ListJobs lista todos los jobs
func (m *Master) ListJobs(w http.ResponseWriter, r *http.Request) {
	m.jobsMu.RLock()
	jobs := make([]*models.Job, 0, len(m.jobs))
	for _, job := range m.jobs {
		jobs = append(jobs, job)
	}
	m.jobsMu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(jobs)
}

// UpdateTaskStatus actualiza el estado de una tarea
func (m *Master) UpdateTaskStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	taskID := vars["id"]

	var result models.TaskResult
	if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	m.scheduler.UpdateTaskStatus(taskID, result.Status, result.Error)

	m.logger.WithFields(logrus.Fields{
		"task_id": taskID,
		"status":  result.Status,
	}).Info("Task status updated")

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// GetMetrics retorna métricas del sistema
func (m *Master) GetMetrics(w http.ResponseWriter, r *http.Request) {
	m.jobsMu.RLock()
	defer m.jobsMu.RUnlock()

	var totalJobs, runningJobs, succeededJobs, failedJobs int
	for _, job := range m.jobs {
		totalJobs++
		switch job.Status {
		case models.JobStatusRunning:
			runningJobs++
		case models.JobStatusSucceeded:
			succeededJobs++
		case models.JobStatusFailed:
			failedJobs++
		}
	}

	workers := m.scheduler.ListWorkers()
	var activeWorkers, totalActiveTasks int
	for _, w := range workers {
		if w.Status == models.WorkerStatusUp {
			activeWorkers++
			totalActiveTasks += w.ActiveTasks
		}
	}

	metrics := map[string]interface{}{
		"jobs": map[string]int{
			"total":     totalJobs,
			"running":   runningJobs,
			"succeeded": succeededJobs,
			"failed":    failedJobs,
		},
		"workers": map[string]int{
			"total":        len(workers),
			"active":       activeWorkers,
			"active_tasks": totalActiveTasks,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}
