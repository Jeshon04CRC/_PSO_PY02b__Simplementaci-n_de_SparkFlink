package operators

import (
	"batch-dag-engine/internal/models"
	"fmt"
)

// ReduceFunction es una función de reducción
type ReduceFunction func([]interface{}) interface{}

// ReduceByKey agrupa por clave y reduce valores
func ReduceByKey(partition models.Partition, keyField string, fn string) (models.Partition, error) {
	reduceFn, err := GetReduceFunction(fn)
	if err != nil {
		return nil, err
	}

	// Agrupar por clave
	grouped := make(map[string][]interface{})
	for _, record := range partition {
		key := fmt.Sprintf("%v", record[keyField])

		// Recolectar valores (todos los campos excepto la clave)
		for field, value := range record {
			if field != keyField {
				groupKey := key + ":" + field
				grouped[groupKey] = append(grouped[groupKey], value)
			}
		}
	}

	// Reducir cada grupo
	var result models.Partition
	processedKeys := make(map[string]models.Record)

	for groupKey, values := range grouped {
		// Extraer la clave original
		parts := splitGroupKey(groupKey)
		key := parts[0]
		field := parts[1]

		// Obtener o crear el record para esta clave
		if _, exists := processedKeys[key]; !exists {
			processedKeys[key] = make(models.Record)
			processedKeys[key][keyField] = key
		}

		// Aplicar reduce
		reduced := reduceFn(values)
		processedKeys[key][field] = reduced
	}

	// Convertir map a slice
	for _, record := range processedKeys {
		result = append(result, record)
	}

	return result, nil
}

// splitGroupKey divide la clave compuesta
func splitGroupKey(groupKey string) []string {
	for i, c := range groupKey {
		if c == ':' {
			return []string{groupKey[:i], groupKey[i+1:]}
		}
	}
	return []string{groupKey, "value"}
}

// Reduce aplica una función de reducción sin agrupar
func Reduce(partition models.Partition, fn string) (models.Record, error) {
	reduceFn, err := GetReduceFunction(fn)
	if err != nil {
		return nil, err
	}

	if len(partition) == 0 {
		return make(models.Record), nil
	}

	// Recolectar todos los valores por campo
	fieldValues := make(map[string][]interface{})
	for _, record := range partition {
		for field, value := range record {
			fieldValues[field] = append(fieldValues[field], value)
		}
	}

	// Reducir cada campo
	result := make(models.Record)
	for field, values := range fieldValues {
		result[field] = reduceFn(values)
	}

	return result, nil
}

// GetReduceFunction retorna la función de reducción por nombre
func GetReduceFunction(name string) (ReduceFunction, error) {
	functions := map[string]ReduceFunction{
		"sum":   sumReduce,
		"count": countReduce,
		"avg":   avgReduce,
		"min":   minReduce,
		"max":   maxReduce,
		"first": firstReduce,
		"last":  lastReduce,
	}

	if fn, ok := functions[name]; ok {
		return fn, nil
	}
	return nil, fmt.Errorf("unknown reduce function: %s", name)
}

// Funciones de reducción predefinidas

func sumReduce(values []interface{}) interface{} {
	var sum float64
	for _, v := range values {
		switch val := v.(type) {
		case float64:
			sum += val
		case int:
			sum += float64(val)
		case string:
			// Intentar convertir string a número
			continue
		}
	}
	return sum
}

func countReduce(values []interface{}) interface{} {
	return len(values)
}

func avgReduce(values []interface{}) interface{} {
	if len(values) == 0 {
		return 0.0
	}
	sum := sumReduce(values)
	if s, ok := sum.(float64); ok {
		return s / float64(len(values))
	}
	return 0.0
}

func minReduce(values []interface{}) interface{} {
	if len(values) == 0 {
		return nil
	}

	min := values[0]
	minVal := toFloat(min)

	for _, v := range values[1:] {
		val := toFloat(v)
		if val < minVal {
			minVal = val
			min = v
		}
	}
	return min
}

func maxReduce(values []interface{}) interface{} {
	if len(values) == 0 {
		return nil
	}

	max := values[0]
	maxVal := toFloat(max)

	for _, v := range values[1:] {
		val := toFloat(v)
		if val > maxVal {
			maxVal = val
			max = v
		}
	}
	return max
}

func firstReduce(values []interface{}) interface{} {
	if len(values) > 0 {
		return values[0]
	}
	return nil
}

func lastReduce(values []interface{}) interface{} {
	if len(values) > 0 {
		return values[len(values)-1]
	}
	return nil
}

// toFloat convierte un valor a float64
func toFloat(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case int:
		return float64(val)
	case string:
		return 0.0
	default:
		return 0.0
	}
}
