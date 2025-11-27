package models

import (
	"encoding/json"
	"time"
)

// JobStatus representa el estado de un job
type JobStatus string

const (
	JobStatusAccepted  JobStatus = "ACCEPTED"
	JobStatusRunning   JobStatus = "RUNNING"
	JobStatusFailed    JobStatus = "FAILED"
	JobStatusSucceeded JobStatus = "SUCCEEDED"
	JobStatusCancelled JobStatus = "CANCELLED"
)

// Job representa un trabajo batch completo
type Job struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	DAG         DAG                    `json:"dag"`
	Parallelism int                    `json:"parallelism"`
	Status      JobStatus              `json:"status"`
	CreatedAt   time.Time              `json:"created_at"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	FinishedAt  *time.Time             `json:"finished_at,omitempty"`
	Progress    float64                `json:"progress"`
	Metrics     *JobMetrics            `json:"metrics,omitempty"`
	Error       string                 `json:"error,omitempty"`
	Config      map[string]interface{} `json:"config,omitempty"`
}

// DAG representa el grafo acíclico dirigido de operadores
type DAG struct {
	Nodes []Node     `json:"nodes"`
	Edges [][]string `json:"edges"` // [["nodeA", "nodeB"], ...]
}

// Node representa un nodo/operador en el DAG
type Node struct {
	ID         string                 `json:"id"`
	Op         string                 `json:"op"` // read_csv, map, filter, reduce_by_key, etc.
	Path       string                 `json:"path,omitempty"`
	Partitions int                    `json:"partitions,omitempty"`
	Fn         string                 `json:"fn,omitempty"`
	Key        string                 `json:"key,omitempty"`
	KeyField   string                 `json:"key_field,omitempty"`
	LeftKey    string                 `json:"left_key,omitempty"`
	RightKey   string                 `json:"right_key,omitempty"`
	JoinType   string                 `json:"join_type,omitempty"`
	Predicate  string                 `json:"predicate,omitempty"`
	OutputPath string                 `json:"output_path,omitempty"`
	Params     map[string]interface{} `json:"params,omitempty"`
}

// JobMetrics contiene métricas de ejecución del job
type JobMetrics struct {
	TotalTasks     int                      `json:"total_tasks"`
	CompletedTasks int                      `json:"completed_tasks"`
	FailedTasks    int                      `json:"failed_tasks"`
	TotalTime      time.Duration            `json:"total_time"`
	Throughput     float64                  `json:"throughput"`
	StageMetrics   map[string]*StageMetrics `json:"stage_metrics,omitempty"`
}

// StageMetrics contiene métricas de una etapa específica
type StageMetrics struct {
	StageName      string        `json:"stage_name"`
	TasksCompleted int           `json:"tasks_completed"`
	TasksFailed    int           `json:"tasks_failed"`
	AvgLatency     time.Duration `json:"avg_latency"`
	DataProcessed  uint64        `json:"data_processed"`
}

// ToJSON convierte el job a JSON
func (j *Job) ToJSON() ([]byte, error) {
	return json.Marshal(j)
}

// FromJSON parsea un job desde JSON
func (j *Job) FromJSON(data []byte) error {
	return json.Unmarshal(data, j)
}
