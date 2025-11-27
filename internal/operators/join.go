package operators

import (
	"batch-dag-engine/internal/models"
	"fmt"
)

// Join realiza un join entre dos particiones
func Join(leftPartition, rightPartition models.Partition, leftKey, rightKey, joinType string) (models.Partition, error) {
	switch joinType {
	case "inner", "":
		return innerJoin(leftPartition, rightPartition, leftKey, rightKey)
	case "left":
		return leftJoin(leftPartition, rightPartition, leftKey, rightKey)
	case "right":
		return rightJoin(leftPartition, rightPartition, leftKey, rightKey)
	default:
		return nil, fmt.Errorf("unsupported join type: %s", joinType)
	}
}

// innerJoin realiza un inner join
func innerJoin(leftPartition, rightPartition models.Partition, leftKey, rightKey string) (models.Partition, error) {
	// Construir hash table de la partición derecha
	rightMap := make(map[string][]models.Record)

	for _, record := range rightPartition {
		key := fmt.Sprintf("%v", record[rightKey])
		rightMap[key] = append(rightMap[key], record)
	}

	// Probe con la partición izquierda
	var result models.Partition
	for _, leftRecord := range leftPartition {
		key := fmt.Sprintf("%v", leftRecord[leftKey])

		if rightRecords, exists := rightMap[key]; exists {
			for _, rightRecord := range rightRecords {
				joined := mergeRecords(leftRecord, rightRecord, "left_", "right_")
				result = append(result, joined)
			}
		}
	}

	return result, nil
}

// leftJoin realiza un left join
func leftJoin(leftPartition, rightPartition models.Partition, leftKey, rightKey string) (models.Partition, error) {
	// Construir hash table de la partición derecha
	rightMap := make(map[string][]models.Record)

	for _, record := range rightPartition {
		key := fmt.Sprintf("%v", record[rightKey])
		rightMap[key] = append(rightMap[key], record)
	}

	// Probe con la partición izquierda
	var result models.Partition
	for _, leftRecord := range leftPartition {
		key := fmt.Sprintf("%v", leftRecord[leftKey])

		if rightRecords, exists := rightMap[key]; exists {
			for _, rightRecord := range rightRecords {
				joined := mergeRecords(leftRecord, rightRecord, "left_", "right_")
				result = append(result, joined)
			}
		} else {
			// No hay match, incluir solo registro izquierdo
			joined := prefixRecord(leftRecord, "left_")
			result = append(result, joined)
		}
	}

	return result, nil
}

// rightJoin realiza un right join
func rightJoin(leftPartition, rightPartition models.Partition, leftKey, rightKey string) (models.Partition, error) {
	// Construir hash table de la partición izquierda
	leftMap := make(map[string][]models.Record)

	for _, record := range leftPartition {
		key := fmt.Sprintf("%v", record[leftKey])
		leftMap[key] = append(leftMap[key], record)
	}

	// Probe con la partición derecha
	var result models.Partition
	for _, rightRecord := range rightPartition {
		key := fmt.Sprintf("%v", rightRecord[rightKey])

		if leftRecords, exists := leftMap[key]; exists {
			for _, leftRecord := range leftRecords {
				joined := mergeRecords(leftRecord, rightRecord, "left_", "right_")
				result = append(result, joined)
			}
		} else {
			// No hay match, incluir solo registro derecho
			joined := prefixRecord(rightRecord, "right_")
			result = append(result, joined)
		}
	}

	return result, nil
}

// mergeRecords combina dos records con prefijos
func mergeRecords(left, right models.Record, leftPrefix, rightPrefix string) models.Record {
	result := make(models.Record)

	for k, v := range left {
		result[leftPrefix+k] = v
	}

	for k, v := range right {
		result[rightPrefix+k] = v
	}

	return result
}

// prefixRecord agrega prefijo a todas las claves
func prefixRecord(record models.Record, prefix string) models.Record {
	result := make(models.Record)

	for k, v := range record {
		result[prefix+k] = v
	}

	return result
}

// HashJoin realiza un hash join entre múltiples particiones
func HashJoin(leftPartitions, rightPartitions []models.Partition, leftKey, rightKey, joinType string) ([]models.Partition, error) {
	if len(leftPartitions) != len(rightPartitions) {
		return nil, fmt.Errorf("partition count mismatch: left=%d, right=%d",
			len(leftPartitions), len(rightPartitions))
	}

	result := make([]models.Partition, len(leftPartitions))

	for i := range leftPartitions {
		joined, err := Join(leftPartitions[i], rightPartitions[i], leftKey, rightKey, joinType)
		if err != nil {
			return nil, err
		}
		result[i] = joined
	}

	return result, nil
}
