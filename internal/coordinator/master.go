package coordinator

import (
	"batch-dag-engine/internal/models"
	"batch-dag-engine/internal/scheduler"
	"batch-dag-engine/internal/storage"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// Master es el coordinador central
type Master struct {
	scheduler    *scheduler.Scheduler
	jobs         map[string]*models.Job
	jobsMu       sync.RWMutex
	resultStore  *storage.ResultStore
	port         int
	logger       *logrus.Logger
	shutdownChan chan struct{}
}

// NewMaster crea un nuevo master
func NewMaster(port int) *Master {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})

	return &Master{
		scheduler:    scheduler.NewScheduler(),
		jobs:         make(map[string]*models.Job),
		resultStore:  storage.NewResultStore("./tmp/results"),
		port:         port,
		logger:       logger,
		shutdownChan: make(chan struct{}),
	}
}

// Start inicia el master
func (m *Master) Start() error {
	// Iniciar monitoreo de workers
	go m.monitorWorkers()

	// Iniciar servidor HTTP
	router := m.setupRoutes()
	addr := fmt.Sprintf(":%d", m.port)

	m.logger.WithField("address", addr).Info("Master starting")

	return http.ListenAndServe(addr, router)
}

// setupRoutes configura las rutas HTTP
func (m *Master) setupRoutes() *mux.Router {
	router := mux.NewRouter()

	// API v1
	api := router.PathPrefix("/api/v1").Subrouter()

	// Workers
	api.HandleFunc("/workers/register", m.RegisterWorker).Methods("POST")
	api.HandleFunc("/workers/{id}/heartbeat", m.Heartbeat).Methods("POST")
	api.HandleFunc("/workers", m.ListWorkers).Methods("GET")
	api.HandleFunc("/workers/{id}", m.GetWorker).Methods("GET")

	// Jobs
	api.HandleFunc("/jobs", m.SubmitJob).Methods("POST")
	api.HandleFunc("/jobs/{id}", m.GetJobStatus).Methods("GET")
	api.HandleFunc("/jobs/{id}/results", m.GetJobResults).Methods("GET")
	api.HandleFunc("/jobs", m.ListJobs).Methods("GET")

	// Tasks (interno)
	api.HandleFunc("/tasks/{id}/status", m.UpdateTaskStatus).Methods("POST")

	// Metrics
	api.HandleFunc("/metrics", m.GetMetrics).Methods("GET")

	// Health
	api.HandleFunc("/health", m.Health).Methods("GET")

	return router
}

// RegisterWorker maneja el registro de workers
func (m *Master) RegisterWorker(w http.ResponseWriter, r *http.Request) {
	var reg models.WorkerRegistration
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	worker := &models.Worker{
		ID:            reg.ID,
		Address:       reg.Address,
		Status:        models.WorkerStatusUp,
		LastHeartbeat: time.Now(),
		PoolSize:      reg.PoolSize,
	}

	m.scheduler.RegisterWorker(worker)

	m.logger.WithFields(logrus.Fields{
		"worker_id": worker.ID,
		"address":   worker.Address,
	}).Info("Worker registered")

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(worker)
}

// Heartbeat maneja los heartbeats de workers
func (m *Master) Heartbeat(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	workerID := vars["id"]

	var hb models.Heartbeat
	if err := json.NewDecoder(r.Body).Decode(&hb); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	worker, err := m.scheduler.GetWorker(workerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	worker.LastHeartbeat = time.Now()
	worker.ActiveTasks = hb.ActiveTasks
	worker.Metrics = hb.Metrics
	worker.Status = models.WorkerStatusUp

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// ListWorkers lista todos los workers
func (m *Master) ListWorkers(w http.ResponseWriter, r *http.Request) {
	workers := m.scheduler.ListWorkers()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(workers)
}

// GetWorker obtiene información de un worker
func (m *Master) GetWorker(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	workerID := vars["id"]

	worker, err := m.scheduler.GetWorker(workerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(worker)
}

// Health endpoint de salud
func (m *Master) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "healthy",
		"workers": len(m.scheduler.ListWorkers()),
		"jobs":    len(m.jobs),
	})
}
