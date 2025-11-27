package executor

import (
	"batch-dag-engine/internal/models"
	"batch-dag-engine/internal/operators"
	"batch-dag-engine/internal/storage"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// Worker ejecuta tareas
type Worker struct {
	id           string
	masterAddr   string
	addr         string
	port         int
	poolSize     int
	taskChan     chan *models.Task
	activeTasks  int
	tasksMu      sync.RWMutex
	cache        *storage.PartitionCache
	resultStore  *storage.ResultStore
	logger       *logrus.Logger
	shutdownChan chan struct{}
}

// NewWorker crea un nuevo worker
func NewWorker(id, masterAddr string, port, poolSize int) *Worker {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})

	return &Worker{
		id:           id,
		masterAddr:   masterAddr,
		addr:         fmt.Sprintf("http://localhost:%d", port),
		port:         port,
		poolSize:     poolSize,
		taskChan:     make(chan *models.Task, 100),
		cache:        storage.NewPartitionCache(512*1024*1024, "./tmp/spill"),
		resultStore:  storage.NewResultStore("./tmp/results"),
		logger:       logger,
		shutdownChan: make(chan struct{}),
	}
}

// Start inicia el worker
func (w *Worker) Start() error {
	// Registrar con el master
	if err := w.register(); err != nil {
		return fmt.Errorf("failed to register with master: %w", err)
	}

	// Iniciar pool de ejecutores
	for i := 0; i < w.poolSize; i++ {
		go w.taskExecutor(i)
	}

	// Iniciar heartbeats
	go w.sendHeartbeats()

	// Iniciar servidor HTTP
	router := w.setupRoutes()
	addr := fmt.Sprintf(":%d", w.port)

	w.logger.WithFields(logrus.Fields{
		"id":      w.id,
		"address": addr,
	}).Info("Worker starting")

	return http.ListenAndServe(addr, router)
}

// setupRoutes configura las rutas HTTP
func (w *Worker) setupRoutes() *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/tasks", w.ReceiveTask).Methods("POST")
	router.HandleFunc("/health", w.Health).Methods("GET")
	router.HandleFunc("/metrics", w.Metrics).Methods("GET")

	return router
}

// register registra el worker con el master
func (w *Worker) register() error {
	reg := models.WorkerRegistration{
		ID:       w.id,
		Address:  w.addr,
		PoolSize: w.poolSize,
	}

	regJSON, err := json.Marshal(reg)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/api/v1/workers/register", w.masterAddr)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(regJSON))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("registration failed with status: %d", resp.StatusCode)
	}

	w.logger.Info("Registered with master")
	return nil
}

// sendHeartbeats envía heartbeats periódicos al master
func (w *Worker) sendHeartbeats() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.sendHeartbeat()
		case <-w.shutdownChan:
			return
		}
	}
}

// sendHeartbeat envía un heartbeat al master
func (w *Worker) sendHeartbeat() {
	w.tasksMu.RLock()
	activeTasks := w.activeTasks
	w.tasksMu.RUnlock()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	hb := models.Heartbeat{
		WorkerID:    w.id,
		Timestamp:   time.Now(),
		ActiveTasks: activeTasks,
		Metrics: models.WorkerMetrics{
			MemoryUsage: m.Alloc,
		},
	}

	hbJSON, err := json.Marshal(hb)
	if err != nil {
		w.logger.WithError(err).Error("Failed to marshal heartbeat")
		return
	}

	url := fmt.Sprintf("%s/api/v1/workers/%s/heartbeat", w.masterAddr, w.id)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(hbJSON))
	if err != nil {
		w.logger.WithError(err).Error("Failed to send heartbeat")
		return
	}
	defer resp.Body.Close()
}

// ReceiveTask recibe una tarea del master
func (w *Worker) ReceiveTask(wr http.ResponseWriter, r *http.Request) {
	var task models.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(wr, err.Error(), http.StatusBadRequest)
		return
	}

	w.logger.WithField("task_id", task.ID).Info("Task received")

	// Ejecutar tarea sincrónicamente
	result := w.executeTask(&task)

	wr.Header().Set("Content-Type", "application/json")
	json.NewEncoder(wr).Encode(result)
}

// Health endpoint de salud
func (w *Worker) Health(wr http.ResponseWriter, r *http.Request) {
	w.tasksMu.RLock()
	activeTasks := w.activeTasks
	w.tasksMu.RUnlock()

	wr.Header().Set("Content-Type", "application/json")
	json.NewEncoder(wr).Encode(map[string]interface{}{
		"status":       "healthy",
		"active_tasks": activeTasks,
		"pool_size":    w.poolSize,
	})
}

// Metrics endpoint de métricas
func (w *Worker) Metrics(wr http.ResponseWriter, r *http.Request) {
	w.tasksMu.RLock()
	activeTasks := w.activeTasks
	w.tasksMu.RUnlock()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	wr.Header().Set("Content-Type", "application/json")
	json.NewEncoder(wr).Encode(map[string]interface{}{
		"active_tasks": activeTasks,
		"pool_size":    w.poolSize,
		"memory_usage": m.Alloc,
		"cache_stats":  w.cache.Stats(),
	})
}

// taskExecutor ejecuta tareas del canal
func (w *Worker) taskExecutor(id int) {
	for task := range w.taskChan {
		w.tasksMu.Lock()
		w.activeTasks++
		w.tasksMu.Unlock()

		w.executeTask(task)

		w.tasksMu.Lock()
		w.activeTasks--
		w.tasksMu.Unlock()
	}
}

// executeTask ejecuta una tarea
func (w *Worker) executeTask(task *models.Task) models.TaskResult {
	startTime := time.Now()

	result := models.TaskResult{
		TaskID:    task.ID,
		AttemptID: task.GetAttemptID(),
		Status:    models.TaskStatusSucceeded,
	}

	// Ejecutar operador según el tipo
	partition, err := w.executeOperator(task)
	if err != nil {
		result.Status = models.TaskStatusFailed
		result.Error = err.Error()

		w.logger.WithFields(logrus.Fields{
			"task_id": task.ID,
			"error":   err.Error(),
		}).Error("Task execution failed")

		return result
	}

	// Guardar resultado
	outputPath, err := w.resultStore.SavePartition(
		task.JobID,
		task.NodeID,
		task.PartitionID,
		partition,
		"jsonl",
	)
	if err != nil {
		result.Status = models.TaskStatusFailed
		result.Error = fmt.Sprintf("failed to save result: %v", err)
		return result
	}

	result.OutputPath = outputPath
	result.Metrics = models.TaskMetrics{
		RecordsProcessed: uint64(len(partition)),
		Duration:         time.Since(startTime),
	}

	w.logger.WithFields(logrus.Fields{
		"task_id":  task.ID,
		"records":  len(partition),
		"duration": time.Since(startTime).String(),
	}).Info("Task completed successfully")

	return result
}

// executeOperator ejecuta un operador específico
func (w *Worker) executeOperator(task *models.Task) (models.Partition, error) {
	node := task.Node

	switch node.Op {
	case "read_csv":
		partitions, err := operators.ReadCSV(node.Path, task.PartitionID+1)
		if err != nil {
			return nil, err
		}
		if task.PartitionID < len(partitions) {
			return partitions[task.PartitionID], nil
		}
		return models.Partition{}, nil

	case "read_jsonl":
		partitions, err := operators.ReadJSONL(node.Path, task.PartitionID+1)
		if err != nil {
			return nil, err
		}
		if task.PartitionID < len(partitions) {
			return partitions[task.PartitionID], nil
		}
		return models.Partition{}, nil

	case "map":
		partition, err := w.loadInputPartition(task)
		if err != nil {
			return nil, err
		}
		return operators.Map(partition, node.Fn)

	case "filter":
		partition, err := w.loadInputPartition(task)
		if err != nil {
			return nil, err
		}
		return operators.Filter(partition, node.Predicate)

	case "flat_map":
		partition, err := w.loadInputPartition(task)
		if err != nil {
			return nil, err
		}
		return operators.FlatMap(partition, node.Fn)

	case "reduce_by_key":
		partition, err := w.loadInputPartition(task)
		if err != nil {
			return nil, err
		}
		reduced, err := operators.ReduceByKey(partition, node.KeyField, node.Fn)
		if err != nil {
			return nil, err
		}
		return reduced, nil

	default:
		return nil, fmt.Errorf("unknown operator: %s", node.Op)
	}
}

// loadInputPartition carga la partición de entrada
func (w *Worker) loadInputPartition(task *models.Task) (models.Partition, error) {
	// Intentar cargar desde cache
	cacheKey := fmt.Sprintf("%s-%s-%d", task.JobID, task.NodeID, task.PartitionID)
	partition, err := w.cache.Get(cacheKey)
	if err == nil {
		return partition, nil
	}

	// Si no está en cache, cargar desde disco (implementación simplificada)
	// En producción, esto cargaría desde el output del nodo anterior
	return models.Partition{}, nil
}
