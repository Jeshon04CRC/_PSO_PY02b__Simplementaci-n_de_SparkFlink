package coordinator

import (
	"batch-dag-engine/internal/models"
	"batch-dag-engine/internal/scheduler"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

const (
	MaxRetries = 3
	RetryDelay = 2 * time.Second
)

// executeJob ejecuta un job completo
func (m *Master) executeJob(job *models.Job) {
	startTime := time.Now()

	// Actualizar estado
	job.Status = models.JobStatusRunning
	now := time.Now()
	job.StartedAt = &now

	m.logger.WithField("job_id", job.ID).Info("Starting job execution")

	// Obtener stages del DAG
	stages, err := scheduler.TopologicalSort(job.DAG)
	if err != nil {
		m.failJob(job, fmt.Sprintf("failed to sort DAG: %v", err))
		return
	}

	// Ejecutar cada stage secuencialmente
	for stageIdx, stage := range stages {
		m.logger.WithFields(logrus.Fields{
			"job_id": job.ID,
			"stage":  stageIdx,
			"nodes":  len(stage),
		}).Info("Executing stage")

		if err := m.executeStage(job, stage, stageIdx); err != nil {
			m.failJob(job, fmt.Sprintf("stage %d failed: %v", stageIdx, err))
			return
		}

		// Actualizar progreso
		progress := float64(stageIdx+1) / float64(len(stages)) * 100
		job.Progress = progress
	}

	// Job completado exitosamente
	job.Status = models.JobStatusSucceeded
	finishTime := time.Now()
	job.FinishedAt = &finishTime
	job.Progress = 100

	duration := finishTime.Sub(startTime)
	m.logger.WithFields(logrus.Fields{
		"job_id":   job.ID,
		"duration": duration.String(),
	}).Info("Job completed successfully")
}

// executeStage ejecuta un stage del DAG
func (m *Master) executeStage(job *models.Job, stage []models.Node, stageIdx int) error {
	// Para cada nodo en el stage, crear tareas
	var allTasks []*models.Task

	for _, node := range stage {
		tasks, err := m.createTasksForNode(job, &node, stageIdx)
		if err != nil {
			return fmt.Errorf("failed to create tasks for node %s: %w", node.ID, err)
		}
		allTasks = append(allTasks, tasks...)
	}

	// Ejecutar todas las tareas del stage
	if err := m.executeTasks(allTasks); err != nil {
		return err
	}

	return nil
}

// createTasksForNode crea tareas para un nodo
func (m *Master) createTasksForNode(job *models.Job, node *models.Node, stageIdx int) ([]*models.Task, error) {
	var tasks []*models.Task

	// Determinar número de particiones
	numPartitions := job.Parallelism
	if node.Partitions > 0 {
		numPartitions = node.Partitions
	}

	// Crear una tarea por partición
	for i := 0; i < numPartitions; i++ {
		task := &models.Task{
			ID:          uuid.New().String(),
			JobID:       job.ID,
			NodeID:      node.ID,
			PartitionID: i,
			Attempt:     0,
			Status:      models.TaskStatusPending,
			CreatedAt:   time.Now(),
			Node:        node,
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

// executeTasks ejecuta un conjunto de tareas en paralelo
func (m *Master) executeTasks(tasks []*models.Task) error {
	if len(tasks) == 0 {
		return nil
	}

	// Canal para resultados
	results := make(chan error, len(tasks))

	// Ejecutar tareas en paralelo
	for _, task := range tasks {
		go func(t *models.Task) {
			results <- m.executeTaskWithRetry(t)
		}(task)
	}

	// Esperar a que todas terminen
	var firstError error
	for i := 0; i < len(tasks); i++ {
		if err := <-results; err != nil && firstError == nil {
			firstError = err
		}
	}

	return firstError
}

// executeTaskWithRetry ejecuta una tarea con reintentos
func (m *Master) executeTaskWithRetry(task *models.Task) error {
	var lastError error

	for attempt := 0; attempt <= MaxRetries; attempt++ {
		task.Attempt = attempt

		m.logger.WithFields(logrus.Fields{
			"task_id": task.ID,
			"attempt": attempt,
		}).Info("Executing task")

		err := m.executeTask(task)
		if err == nil {
			task.Status = models.TaskStatusSucceeded
			return nil
		}

		lastError = err
		task.Status = models.TaskStatusRetrying

		m.logger.WithFields(logrus.Fields{
			"task_id": task.ID,
			"attempt": attempt,
			"error":   err.Error(),
		}).Warn("Task failed, retrying")

		if attempt < MaxRetries {
			time.Sleep(RetryDelay * time.Duration(attempt+1))
		}
	}

	task.Status = models.TaskStatusFailed
	task.Error = lastError.Error()
	return fmt.Errorf("task failed after %d attempts: %w", MaxRetries, lastError)
}

// executeTask ejecuta una tarea individual
func (m *Master) executeTask(task *models.Task) error {
	// Seleccionar worker
	worker, err := m.scheduler.SelectWorker()
	if err != nil {
		return fmt.Errorf("no workers available: %w", err)
	}

	task.WorkerID = worker.ID
	task.Status = models.TaskStatusRunning
	now := time.Now()
	task.StartedAt = &now

	// Incrementar tareas activas del worker
	worker.ActiveTasks++

	// Enviar tarea al worker
	if err := m.sendTaskToWorker(worker, task); err != nil {
		worker.ActiveTasks--
		return err
	}

	// Decrementar tareas activas al finalizar
	worker.ActiveTasks--

	return nil
}

// sendTaskToWorker envía una tarea a un worker
func (m *Master) sendTaskToWorker(worker *models.Worker, task *models.Task) error {
	url := fmt.Sprintf("%s/tasks", worker.Address)

	taskJSON, err := json.Marshal(task)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(taskJSON))
	if err != nil {
		return fmt.Errorf("failed to send task to worker: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("worker returned error: %d", resp.StatusCode)
	}

	var result models.TaskResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode task result: %w", err)
	}

	if result.Status == models.TaskStatusFailed {
		return fmt.Errorf("task failed on worker: %s", result.Error)
	}

	task.OutputPath = result.OutputPath
	task.Metrics = result.Metrics
	finishTime := time.Now()
	task.FinishedAt = &finishTime

	return nil
}

// failJob marca un job como fallido
func (m *Master) failJob(job *models.Job, reason string) {
	job.Status = models.JobStatusFailed
	job.Error = reason
	now := time.Now()
	job.FinishedAt = &now

	m.logger.WithFields(logrus.Fields{
		"job_id": job.ID,
		"error":  reason,
	}).Error("Job failed")
}

// monitorWorkers monitorea el estado de los workers
func (m *Master) monitorWorkers() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.checkWorkerHealth()
		case <-m.shutdownChan:
			return
		}
	}
}

// checkWorkerHealth verifica la salud de los workers
func (m *Master) checkWorkerHealth() {
	workers := m.scheduler.ListWorkers()
	timeout := 6 * time.Second

	for _, worker := range workers {
		if !worker.IsHealthy(timeout) && worker.Status == models.WorkerStatusUp {
			worker.Status = models.WorkerStatusDown

			m.logger.WithField("worker_id", worker.ID).Warn("Worker marked as DOWN")

			// Replanificar tareas del worker
			m.rescheduleTasks(worker.ID)
		}
	}
}

// rescheduleTasks replanifica las tareas de un worker caído
func (m *Master) rescheduleTasks(workerID string) {
	tasks := m.scheduler.GetTasksForWorker(workerID)

	for _, task := range tasks {
		if task.Status == models.TaskStatusRunning {
			m.logger.WithFields(logrus.Fields{
				"task_id":   task.ID,
				"worker_id": workerID,
			}).Info("Rescheduling task from failed worker")

			task.Status = models.TaskStatusPending
			task.WorkerID = ""

			// Reintentar la tarea
			go m.executeTaskWithRetry(task)
		}
	}
}
