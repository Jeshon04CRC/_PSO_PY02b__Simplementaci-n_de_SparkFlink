package operators

import (
	"batch-dag-engine/internal/models"
	"fmt"
	"strings"
)

// PredicateFunction es una función de filtro
type PredicateFunction func(models.Record) bool

// Filter filtra records según un predicado
func Filter(partition models.Partition, predicate string) (models.Partition, error) {
	predicateFn, err := GetPredicate(predicate)
	if err != nil {
		return nil, err
	}

	var result models.Partition
	for _, record := range partition {
		if predicateFn(record) {
			result = append(result, record)
		}
	}

	return result, nil
}

// GetPredicate retorna la función predicado por nombre
func GetPredicate(name string) (PredicateFunction, error) {
	predicates := map[string]PredicateFunction{
		"not_empty":      notEmptyPredicate,
		"has_text":       hasTextPredicate,
		"valid_count":    validCountPredicate,
		"positive_value": positiveValuePredicate,
	}

	if fn, ok := predicates[name]; ok {
		return fn, nil
	}

	// Intentar parsear predicados dinámicos
	if strings.Contains(name, ">") || strings.Contains(name, "<") || strings.Contains(name, "==") {
		return createDynamicPredicate(name), nil
	}

	return nil, fmt.Errorf("unknown predicate: %s", name)
}

// Predicados predefinidos

func notEmptyPredicate(record models.Record) bool {
	for _, v := range record {
		if str, ok := v.(string); ok && str != "" {
			return true
		}
	}
	return false
}

func hasTextPredicate(record models.Record) bool {
	if text, ok := record["text"].(string); ok {
		return text != ""
	}
	return false
}

func validCountPredicate(record models.Record) bool {
	if count, ok := record["count"].(float64); ok {
		return count > 0
	}
	if count, ok := record["count"].(int); ok {
		return count > 0
	}
	return false
}

func positiveValuePredicate(record models.Record) bool {
	if value, ok := record["value"].(float64); ok {
		return value > 0
	}
	return false
}

// createDynamicPredicate crea un predicado dinámico simple
func createDynamicPredicate(expression string) PredicateFunction {
	return func(record models.Record) bool {
		// Implementación simplificada
		// En producción, usar un parser de expresiones
		if strings.Contains(expression, ">") {
			return true // Simplificado
		}
		return true
	}
}
