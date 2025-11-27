package scheduler

import (
	"batch-dag-engine/internal/models"
	"fmt"
	"sort"
	"sync"
)

// Scheduler maneja la planificación de tareas
type Scheduler struct {
	workers      map[string]*models.Worker
	tasks        map[string]*models.Task
	mu           sync.RWMutex
	taskQueue    chan *models.Task
	workerPicker WorkerPicker
}

// WorkerPicker es una interfaz para seleccionar workers
type WorkerPicker interface {
	SelectWorker(workers map[string]*models.Worker) (*models.Worker, error)
}

// NewScheduler crea un nuevo planificador
func NewScheduler() *Scheduler {
	return &Scheduler{
		workers:      make(map[string]*models.Worker),
		tasks:        make(map[string]*models.Task),
		taskQueue:    make(chan *models.Task, 1000),
		workerPicker: &RoundRobinPicker{},
	}
}

// RegisterWorker registra un nuevo worker
func (s *Scheduler) RegisterWorker(worker *models.Worker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.workers[worker.ID] = worker
}

// UnregisterWorker elimina un worker
func (s *Scheduler) UnregisterWorker(workerID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.workers, workerID)
}

// GetWorker obtiene un worker por ID
func (s *Scheduler) GetWorker(workerID string) (*models.Worker, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if worker, ok := s.workers[workerID]; ok {
		return worker, nil
	}
	return nil, fmt.Errorf("worker not found: %s", workerID)
}

// ListWorkers lista todos los workers
func (s *Scheduler) ListWorkers() []*models.Worker {
	s.mu.RLock()
	defer s.mu.RUnlock()

	workers := make([]*models.Worker, 0, len(s.workers))
	for _, w := range s.workers {
		workers = append(workers, w)
	}
	return workers
}

// SelectWorker selecciona un worker disponible
func (s *Scheduler) SelectWorker() (*models.Worker, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if len(s.workers) == 0 {
		return nil, fmt.Errorf("no workers available")
	}

	return s.workerPicker.SelectWorker(s.workers)
}

// ScheduleTask agenda una tarea
func (s *Scheduler) ScheduleTask(task *models.Task) error {
	s.mu.Lock()
	s.tasks[task.ID] = task
	s.mu.Unlock()

	select {
	case s.taskQueue <- task:
		return nil
	default:
		return fmt.Errorf("task queue is full")
	}
}

// GetTask obtiene una tarea por ID
func (s *Scheduler) GetTask(taskID string) (*models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if task, ok := s.tasks[taskID]; ok {
		return task, nil
	}
	return nil, fmt.Errorf("task not found: %s", taskID)
}

// UpdateTaskStatus actualiza el estado de una tarea
func (s *Scheduler) UpdateTaskStatus(taskID string, status models.TaskStatus, error string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task, ok := s.tasks[taskID]; ok {
		task.Status = status
		task.Error = error
	}
}

// GetTasksForWorker obtiene las tareas de un worker
func (s *Scheduler) GetTasksForWorker(workerID string) []*models.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var tasks []*models.Task
	for _, task := range s.tasks {
		if task.WorkerID == workerID {
			tasks = append(tasks, task)
		}
	}
	return tasks
}

// RoundRobinPicker selecciona workers en round-robin considerando carga
type RoundRobinPicker struct {
	lastIndex int
	mu        sync.Mutex
}

// SelectWorker implementa la selección round-robin con awareness de carga
func (p *RoundRobinPicker) SelectWorker(workers map[string]*models.Worker) (*models.Worker, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Convertir a slice y ordenar por ID para consistencia
	workerList := make([]*models.Worker, 0, len(workers))
	for _, w := range workers {
		if w.Status == models.WorkerStatusUp {
			workerList = append(workerList, w)
		}
	}

	if len(workerList) == 0 {
		return nil, fmt.Errorf("no healthy workers available")
	}

	sort.Slice(workerList, func(i, j int) bool {
		return workerList[i].ID < workerList[j].ID
	})

	// Encontrar worker con menor carga
	minLoad := workerList[0].ActiveTasks
	selectedWorker := workerList[0]

	for _, w := range workerList[1:] {
		if w.ActiveTasks < minLoad {
			minLoad = w.ActiveTasks
			selectedWorker = w
		}
	}

	return selectedWorker, nil
}
