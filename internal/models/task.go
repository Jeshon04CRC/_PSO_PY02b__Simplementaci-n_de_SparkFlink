package models

import "time"

// TaskStatus representa el estado de una tarea
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "PENDING"
	TaskStatusRunning   TaskStatus = "RUNNING"
	TaskStatusSucceeded TaskStatus = "SUCCEEDED"
	TaskStatusFailed    TaskStatus = "FAILED"
	TaskStatusRetrying  TaskStatus = "RETRYING"
)

// Task representa una tarea individual de ejecución
type Task struct {
	ID          string      `json:"id"`
	JobID       string      `json:"job_id"`
	NodeID      string      `json:"node_id"`
	PartitionID int         `json:"partition_id"`
	Attempt     int         `json:"attempt"`
	Status      TaskStatus  `json:"status"`
	WorkerID    string      `json:"worker_id"`
	CreatedAt   time.Time   `json:"created_at"`
	StartedAt   *time.Time  `json:"started_at,omitempty"`
	FinishedAt  *time.Time  `json:"finished_at,omitempty"`
	Error       string      `json:"error,omitempty"`
	InputPaths  []string    `json:"input_paths,omitempty"`
	OutputPath  string      `json:"output_path,omitempty"`
	Node        *Node       `json:"node,omitempty"`
	Metrics     TaskMetrics `json:"metrics"`
}

// TaskMetrics contiene métricas de ejecución de una tarea
type TaskMetrics struct {
	RecordsProcessed uint64        `json:"records_processed"`
	BytesProcessed   uint64        `json:"bytes_processed"`
	Duration         time.Duration `json:"duration"`
	MemoryUsed       uint64        `json:"memory_used"`
}

// TaskResult representa el resultado de una tarea
type TaskResult struct {
	TaskID     string      `json:"task_id"`
	AttemptID  string      `json:"attempt_id"`
	Status     TaskStatus  `json:"status"`
	OutputPath string      `json:"output_path,omitempty"`
	Error      string      `json:"error,omitempty"`
	Metrics    TaskMetrics `json:"metrics"`
}

// GetAttemptID genera un ID único para este intento de ejecución
func (t *Task) GetAttemptID() string {
	return t.ID + "-" + string(rune(t.Attempt))
}
