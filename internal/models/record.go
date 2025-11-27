package models

import (
	"encoding/json"
)

// Record representa un registro de datos
type Record map[string]interface{}

// Partition representa una partición de datos
type Partition []Record

// Get obtiene un valor del record
func (r Record) Get(key string) interface{} {
	return r[key]
}

// GetString obtiene un valor string del record
func (r Record) GetString(key string) string {
	if val, ok := r[key].(string); ok {
		return val
	}
	return ""
}

// GetInt obtiene un valor int del record
func (r Record) GetInt(key string) int {
	if val, ok := r[key].(float64); ok {
		return int(val)
	}
	return 0
}

// GetFloat obtiene un valor float del record
func (r Record) GetFloat(key string) float64 {
	if val, ok := r[key].(float64); ok {
		return val
	}
	return 0.0
}

// Set establece un valor en el record
func (r Record) Set(key string, value interface{}) {
	r[key] = value
}

// Clone crea una copia del record
func (r Record) Clone() Record {
	clone := make(Record)
	for k, v := range r {
		clone[k] = v
	}
	return clone
}

// ToJSON convierte el record a JSON
func (r Record) ToJSON() ([]byte, error) {
	return json.Marshal(r)
}

// Merge combina dos records
func (r Record) Merge(other Record) Record {
	merged := r.Clone()
	for k, v := range other {
		merged[k] = v
	}
	return merged
}

// Size estima el tamaño en bytes del record
func (r Record) Size() uint64 {
	data, _ := json.Marshal(r)
	return uint64(len(data))
}

// PartitionData representa datos particionados
type PartitionData struct {
	PartitionID int       `json:"partition_id"`
	Records     Partition `json:"records"`
	Size        uint64    `json:"size"`
}

// NewPartitionData crea nuevos datos particionados
func NewPartitionData(partitionID int, records Partition) *PartitionData {
	var size uint64
	for _, r := range records {
		size += r.Size()
	}
	return &PartitionData{
		PartitionID: partitionID,
		Records:     records,
		Size:        size,
	}
}
