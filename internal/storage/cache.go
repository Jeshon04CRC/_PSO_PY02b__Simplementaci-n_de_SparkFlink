package storage

import (
	"batch-dag-engine/internal/models"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// PartitionCache maneja el cache de particiones en memoria con spill a disco
type PartitionCache struct {
	data      map[string]*models.PartitionData
	size      uint64
	maxSize   uint64
	spillPath string
	mu        sync.RWMutex
}

// NewPartitionCache crea un nuevo cache de particiones
func NewPartitionCache(maxSize uint64, spillPath string) *PartitionCache {
	// Crear directorio de spill si no existe
	os.MkdirAll(spillPath, 0755)

	return &PartitionCache{
		data:      make(map[string]*models.PartitionData),
		size:      0,
		maxSize:   maxSize,
		spillPath: spillPath,
	}
}

// Put almacena una partición en el cache
func (c *PartitionCache) Put(key string, partition models.Partition) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	partitionData := models.NewPartitionData(0, partition)

	// Verificar si excede el límite
	if c.size+partitionData.Size > c.maxSize {
		// Spill a disco
		if err := c.spillToDisk(key, partition); err != nil {
			return err
		}
		return nil
	}

	// Almacenar en memoria
	c.data[key] = partitionData
	c.size += partitionData.Size

	return nil
}

// Get recupera una partición del cache
func (c *PartitionCache) Get(key string) (models.Partition, error) {
	c.mu.RLock()

	// Verificar si está en memoria
	if partitionData, ok := c.data[key]; ok {
		c.mu.RUnlock()
		return partitionData.Records, nil
	}
	c.mu.RUnlock()

	// Intentar cargar desde disco
	return c.loadFromDisk(key)
}

// spillToDisk escribe una partición a disco
func (c *PartitionCache) spillToDisk(key string, partition models.Partition) error {
	path := filepath.Join(c.spillPath, key+".spill")

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("error creating spill file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	if err := encoder.Encode(partition); err != nil {
		return fmt.Errorf("error encoding partition: %w", err)
	}

	return nil
}

// loadFromDisk carga una partición desde disco
func (c *PartitionCache) loadFromDisk(key string) (models.Partition, error) {
	path := filepath.Join(c.spillPath, key+".spill")

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("partition not found: %s", key)
	}
	defer file.Close()

	var partition models.Partition
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&partition); err != nil {
		return nil, fmt.Errorf("error decoding partition: %w", err)
	}

	return partition, nil
}

// Delete elimina una partición del cache
func (c *PartitionCache) Delete(key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if partitionData, ok := c.data[key]; ok {
		c.size -= partitionData.Size
		delete(c.data, key)
	}

	// Eliminar archivo de spill si existe
	path := filepath.Join(c.spillPath, key+".spill")
	os.Remove(path)

	return nil
}

// Clear limpia todo el cache
func (c *PartitionCache) Clear() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = make(map[string]*models.PartitionData)
	c.size = 0

	// Limpiar archivos de spill
	return os.RemoveAll(c.spillPath)
}

// Size retorna el tamaño actual del cache
func (c *PartitionCache) Size() uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.size
}

// Stats retorna estadísticas del cache
func (c *PartitionCache) Stats() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return map[string]interface{}{
		"size":        c.size,
		"max_size":    c.maxSize,
		"utilization": float64(c.size) / float64(c.maxSize) * 100,
		"partitions":  len(c.data),
	}
}
