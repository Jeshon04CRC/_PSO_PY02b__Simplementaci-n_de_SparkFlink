package models

import "time"

// WorkerStatus representa el estado de un worker
type WorkerStatus string

const (
	WorkerStatusUp      WorkerStatus = "UP"
	WorkerStatusDown    WorkerStatus = "DOWN"
	WorkerStatusUnknown WorkerStatus = "UNKNOWN"
)

// Worker representa un nodo worker
type Worker struct {
	ID            string        `json:"id"`
	Address       string        `json:"address"`
	Status        WorkerStatus  `json:"status"`
	LastHeartbeat time.Time     `json:"last_heartbeat"`
	ActiveTasks   int           `json:"active_tasks"`
	TotalTasks    int           `json:"total_tasks"`
	FailedTasks   int           `json:"failed_tasks"`
	PoolSize      int           `json:"pool_size"`
	Metrics       WorkerMetrics `json:"metrics"`
}

// WorkerMetrics contiene métricas del worker
type WorkerMetrics struct {
	CPUUsage    float64       `json:"cpu_usage"`
	MemoryUsage uint64        `json:"memory_usage"`
	AvgLatency  time.Duration `json:"avg_latency"`
	RetryCount  int           `json:"retry_count"`
}

// WorkerRegistration representa la solicitud de registro de un worker
type WorkerRegistration struct {
	ID       string `json:"id"`
	Address  string `json:"address"`
	PoolSize int    `json:"pool_size"`
}

// Heartbeat representa el mensaje de heartbeat
type Heartbeat struct {
	WorkerID    string        `json:"worker_id"`
	Timestamp   time.Time     `json:"timestamp"`
	ActiveTasks int           `json:"active_tasks"`
	Metrics     WorkerMetrics `json:"metrics"`
}

// IsHealthy verifica si el worker está saludable
func (w *Worker) IsHealthy(timeout time.Duration) bool {
	return time.Since(w.LastHeartbeat) < timeout
}
