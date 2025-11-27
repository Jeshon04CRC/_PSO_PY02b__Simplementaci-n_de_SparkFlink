package operators

import (
	"batch-dag-engine/internal/models"
	"fmt"
	"hash/fnv"
)

// Shuffle redistribuye datos entre particiones basado en una clave
func Shuffle(partitions []models.Partition, keyField string, numPartitions int) []models.Partition {
	output := make([]models.Partition, numPartitions)

	for _, partition := range partitions {
		for _, record := range partition {
			// Calcular hash de la clave
			key := fmt.Sprintf("%v", record[keyField])
			targetPartition := hashKey(key) % numPartitions
			output[targetPartition] = append(output[targetPartition], record)
		}
	}

	return output
}

// hashKey calcula el hash de una clave
func hashKey(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32())
}

// Repartition redistribuye datos uniformemente
func Repartition(partitions []models.Partition, numPartitions int) []models.Partition {
	output := make([]models.Partition, numPartitions)

	idx := 0
	for _, partition := range partitions {
		for _, record := range partition {
			output[idx%numPartitions] = append(output[idx%numPartitions], record)
			idx++
		}
	}

	return output
}

// Coalesce reduce el número de particiones combinándolas
func Coalesce(partitions []models.Partition, numPartitions int) []models.Partition {
	if numPartitions >= len(partitions) {
		return partitions
	}

	output := make([]models.Partition, numPartitions)

	for i, partition := range partitions {
		targetIdx := i % numPartitions
		output[targetIdx] = append(output[targetIdx], partition...)
	}

	return output
}
