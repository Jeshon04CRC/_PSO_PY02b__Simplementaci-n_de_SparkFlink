package operators

import (
	"batch-dag-engine/internal/models"
	"fmt"
	"strings"
)

// MapFunction es una función de mapeo
type MapFunction func(models.Record) models.Record

// Map aplica una función a cada record
func Map(partition models.Partition, fn string) (models.Partition, error) {
	mapFn, err := GetMapFunction(fn)
	if err != nil {
		return nil, err
	}

	result := make(models.Partition, len(partition))
	for i, record := range partition {
		result[i] = mapFn(record)
	}

	return result, nil
}

// GetMapFunction retorna la función de mapeo por nombre
func GetMapFunction(name string) (MapFunction, error) {
	functions := map[string]MapFunction{
		"to_upper":      toUpperMap,
		"to_lower":      toLowerMap,
		"extract_field": extractFieldMap,
		"add_timestamp": addTimestampMap,
		"word_to_count": wordToCountMap,
	}

	if fn, ok := functions[name]; ok {
		return fn, nil
	}
	return nil, fmt.Errorf("unknown map function: %s", name)
}

// Funciones de mapeo predefinidas

func toUpperMap(record models.Record) models.Record {
	result := record.Clone()
	for k, v := range result {
		if str, ok := v.(string); ok {
			result[k] = strings.ToUpper(str)
		}
	}
	return result
}

func toLowerMap(record models.Record) models.Record {
	result := record.Clone()
	for k, v := range result {
		if str, ok := v.(string); ok {
			result[k] = strings.ToLower(str)
		}
	}
	return result
}

func extractFieldMap(record models.Record) models.Record {
	// Extrae solo algunos campos específicos
	result := make(models.Record)
	if val, ok := record["text"]; ok {
		result["text"] = val
	}
	if val, ok := record["timestamp"]; ok {
		result["timestamp"] = val
	}
	return result
}

func addTimestampMap(record models.Record) models.Record {
	result := record.Clone()
	result["processed_at"] = "2025-11-27T00:00:00Z"
	return result
}

func wordToCountMap(record models.Record) models.Record {
	result := make(models.Record)
	if word, ok := record["word"].(string); ok {
		result["word"] = word
		result["count"] = 1
	}
	return result
}
