package operators

import (
	"batch-dag-engine/internal/models"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ReadCSV lee archivos CSV y los divide en particiones
func ReadCSV(path string, partitions int) ([]models.Partition, error) {
	files, err := filepath.Glob(path)
	if err != nil {
		return nil, fmt.Errorf("error finding files: %w", err)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no files found matching pattern: %s", path)
	}

	// Inicializar particiones
	data := make([]models.Partition, partitions)

	for _, file := range files {
		records, err := readCSVFile(file)
		if err != nil {
			return nil, err
		}

		// Distribuir records entre particiones
		for i, record := range records {
			partitionIdx := i % partitions
			data[partitionIdx] = append(data[partitionIdx], record)
		}
	}

	return data, nil
}

// readCSVFile lee un archivo CSV individual
func readCSVFile(path string) ([]models.Record, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("error opening file %s: %w", path, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Leer encabezados
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("error reading headers: %w", err)
	}

	var records []models.Record
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading row: %w", err)
		}

		record := make(models.Record)
		for i, header := range headers {
			if i < len(row) {
				record[header] = row[i]
			}
		}
		records = append(records, record)
	}

	return records, nil
}

// ReadJSONL lee archivos JSONL (JSON Lines)
func ReadJSONL(path string, partitions int) ([]models.Partition, error) {
	files, err := filepath.Glob(path)
	if err != nil {
		return nil, fmt.Errorf("error finding files: %w", err)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no files found matching pattern: %s", path)
	}

	data := make([]models.Partition, partitions)

	for _, file := range files {
		records, err := readJSONLFile(file)
		if err != nil {
			return nil, err
		}

		for i, record := range records {
			partitionIdx := i % partitions
			data[partitionIdx] = append(data[partitionIdx], record)
		}
	}

	return data, nil
}

// readJSONLFile lee un archivo JSONL individual
func readJSONLFile(path string) ([]models.Record, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("error opening file %s: %w", path, err)
	}
	defer file.Close()

	var records []models.Record
	decoder := json.NewDecoder(file)

	for {
		var record models.Record
		err := decoder.Decode(&record)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error decoding JSON: %w", err)
		}
		records = append(records, record)
	}

	return records, nil
}

// WriteCSV escribe datos en formato CSV
func WriteCSV(path string, partition models.Partition) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	defer file.Close()

	if len(partition) == 0 {
		return nil
	}

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Obtener headers del primer record
	var headers []string
	for key := range partition[0] {
		headers = append(headers, key)
	}

	// Escribir headers
	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("error writing headers: %w", err)
	}

	// Escribir datos
	for _, record := range partition {
		row := make([]string, len(headers))
		for i, header := range headers {
			row[i] = fmt.Sprintf("%v", record[header])
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("error writing row: %w", err)
		}
	}

	return nil
}

// WriteJSONL escribe datos en formato JSONL
func WriteJSONL(path string, partition models.Partition) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	for _, record := range partition {
		if err := encoder.Encode(record); err != nil {
			return fmt.Errorf("error encoding record: %w", err)
		}
	}

	return nil
}

// WriteOutput escribe la salida en el formato apropiado
func WriteOutput(path string, partition models.Partition) error {
	// Crear directorio si no existe
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("error creating directory: %w", err)
	}

	// Determinar formato por extensión
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".csv":
		return WriteCSV(path, partition)
	case ".json", ".jsonl":
		return WriteJSONL(path, partition)
	default:
		return WriteJSONL(path, partition) // Default a JSONL
	}
}
