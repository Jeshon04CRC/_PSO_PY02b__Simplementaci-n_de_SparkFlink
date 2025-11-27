package operators

import (
	"batch-dag-engine/internal/models"
	"fmt"
	"strings"
)

// FlatMapFunction es una función que expande un record en múltiples records
type FlatMapFunction func(models.Record) models.Partition

// FlatMap aplica una función que expande cada record
func FlatMap(partition models.Partition, fn string) (models.Partition, error) {
	flatMapFn, err := GetFlatMapFunction(fn)
	if err != nil {
		return nil, err
	}

	var result models.Partition
	for _, record := range partition {
		expanded := flatMapFn(record)
		result = append(result, expanded...)
	}

	return result, nil
}

// GetFlatMapFunction retorna la función flat_map por nombre
func GetFlatMapFunction(name string) (FlatMapFunction, error) {
	functions := map[string]FlatMapFunction{
		"tokenize":    tokenizeFlatMap,
		"split_lines": splitLinesFlatMap,
		"split_words": splitWordsFlatMap,
		"explode":     explodeFlatMap,
	}

	if fn, ok := functions[name]; ok {
		return fn, nil
	}
	return nil, fmt.Errorf("unknown flat_map function: %s", name)
}

// Funciones flat_map predefinidas

func tokenizeFlatMap(record models.Record) models.Partition {
	var result models.Partition

	if text, ok := record["text"].(string); ok {
		words := strings.Fields(text)
		for _, word := range words {
			// Limpiar puntuación
			word = strings.Trim(word, ".,!?;:\"'")
			if word != "" {
				newRecord := make(models.Record)
				newRecord["word"] = word
				// Copiar otros campos si existen
				if ts, ok := record["timestamp"]; ok {
					newRecord["timestamp"] = ts
				}
				result = append(result, newRecord)
			}
		}
	}

	return result
}

func splitLinesFlatMap(record models.Record) models.Partition {
	var result models.Partition

	if text, ok := record["text"].(string); ok {
		lines := strings.Split(text, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" {
				newRecord := make(models.Record)
				newRecord["line"] = line
				result = append(result, newRecord)
			}
		}
	}

	return result
}

func splitWordsFlatMap(record models.Record) models.Partition {
	var result models.Partition

	for key, value := range record {
		if str, ok := value.(string); ok {
			words := strings.Fields(str)
			for _, word := range words {
				newRecord := make(models.Record)
				newRecord["field"] = key
				newRecord["word"] = word
				result = append(result, newRecord)
			}
		}
	}

	return result
}

func explodeFlatMap(record models.Record) models.Partition {
	var result models.Partition

	// Si hay un array, expandirlo
	for key, value := range record {
		if arr, ok := value.([]interface{}); ok {
			for _, item := range arr {
				newRecord := make(models.Record)
				newRecord[key] = item
				// Copiar otros campos
				for k, v := range record {
					if k != key {
						newRecord[k] = v
					}
				}
				result = append(result, newRecord)
			}
			return result
		}
	}

	return models.Partition{record}
}
