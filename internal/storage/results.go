package storage

import (
	"batch-dag-engine/internal/models"
	"fmt"
	"os"
	"path/filepath"
)

// ResultStore maneja el almacenamiento de resultados
type ResultStore struct {
	basePath string
}

// NewResultStore crea un nuevo almacén de resultados
func NewResultStore(basePath string) *ResultStore {
	os.MkdirAll(basePath, 0755)
	return &ResultStore{basePath: basePath}
}

// SavePartition guarda una partición como resultado
func (s *ResultStore) SavePartition(jobID, nodeID string, partitionID int, partition models.Partition, format string) (string, error) {
	// Crear directorio para el job
	jobDir := filepath.Join(s.basePath, jobID, nodeID)
	if err := os.MkdirAll(jobDir, 0755); err != nil {
		return "", fmt.Errorf("error creating job directory: %w", err)
	}

	// Nombre del archivo
	filename := fmt.Sprintf("partition-%d.%s", partitionID, format)
	path := filepath.Join(jobDir, filename)

	// Guardar según formato
	switch format {
	case "json", "jsonl":
		return path, saveAsJSON(path, partition)
	case "csv":
		return path, saveAsCSV(path, partition)
	default:
		return path, saveAsJSON(path, partition)
	}
}

// GetResultPath retorna la ruta de resultados para un job
func (s *ResultStore) GetResultPath(jobID string) string {
	return filepath.Join(s.basePath, jobID)
}

// ListResults lista todos los archivos de resultado para un job
func (s *ResultStore) ListResults(jobID string) ([]string, error) {
	jobPath := filepath.Join(s.basePath, jobID)

	var results []string
	err := filepath.Walk(jobPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			results = append(results, path)
		}
		return nil
	})

	return results, err
}

// CleanJobResults elimina los resultados de un job
func (s *ResultStore) CleanJobResults(jobID string) error {
	jobPath := filepath.Join(s.basePath, jobID)
	return os.RemoveAll(jobPath)
}

// Helper functions
func saveAsJSON(path string, partition models.Partition) error {
	// Usar la función del paquete operators
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// Escribir cada record como una línea JSON
	for _, record := range partition {
		data, _ := record.ToJSON()
		file.Write(data)
		file.Write([]byte("\n"))
	}
	return nil
}

func saveAsCSV(path string, partition models.Partition) error {
	// Implementación básica de CSV
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	if len(partition) == 0 {
		return nil
	}

	// Headers
	var headers []string
	for k := range partition[0] {
		headers = append(headers, k)
	}

	for i, h := range headers {
		if i > 0 {
			file.WriteString(",")
		}
		file.WriteString(h)
	}
	file.WriteString("\n")

	// Datos
	for _, record := range partition {
		for i, h := range headers {
			if i > 0 {
				file.WriteString(",")
			}
			file.WriteString(fmt.Sprintf("%v", record[h]))
		}
		file.WriteString("\n")
	}

	return nil
}
