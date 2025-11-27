package scheduler

import (
	"batch-dag-engine/internal/models"
	"fmt"
)

// TopologicalSort ordena los nodos del DAG en orden topológico
func TopologicalSort(dag models.DAG) ([][]models.Node, error) {
	// Construir mapa de adyacencias
	adjacency := make(map[string][]string)
	inDegree := make(map[string]int)
	nodes := make(map[string]models.Node)

	// Inicializar
	for _, node := range dag.Nodes {
		nodes[node.ID] = node
		inDegree[node.ID] = 0
		adjacency[node.ID] = []string{}
	}

	// Construir grafo
	for _, edge := range dag.Edges {
		if len(edge) != 2 {
			return nil, fmt.Errorf("invalid edge format: %v", edge)
		}
		from, to := edge[0], edge[1]
		adjacency[from] = append(adjacency[from], to)
		inDegree[to]++
	}

	// Encontrar nodos raíz (in-degree = 0)
	var queue []string
	for nodeID, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, nodeID)
		}
	}

	var stages [][]models.Node
	visited := make(map[string]bool)

	for len(queue) > 0 {
		// Procesar todos los nodos del nivel actual (stage)
		var currentStage []models.Node
		var nextQueue []string

		for _, nodeID := range queue {
			if visited[nodeID] {
				continue
			}
			visited[nodeID] = true
			currentStage = append(currentStage, nodes[nodeID])

			// Reducir in-degree de los vecinos
			for _, neighbor := range adjacency[nodeID] {
				inDegree[neighbor]--
				if inDegree[neighbor] == 0 {
					nextQueue = append(nextQueue, neighbor)
				}
			}
		}

		if len(currentStage) > 0 {
			stages = append(stages, currentStage)
		}
		queue = nextQueue
	}

	// Verificar que todos los nodos fueron visitados (no hay ciclos)
	if len(visited) != len(nodes) {
		return nil, fmt.Errorf("DAG contains cycles or unreachable nodes")
	}

	return stages, nil
}

// GetNodeDependencies obtiene las dependencias de un nodo
func GetNodeDependencies(dag models.DAG, nodeID string) []string {
	var dependencies []string

	for _, edge := range dag.Edges {
		if len(edge) == 2 && edge[1] == nodeID {
			dependencies = append(dependencies, edge[0])
		}
	}

	return dependencies
}

// GetNodeOutputs obtiene los nodos que dependen de un nodo
func GetNodeOutputs(dag models.DAG, nodeID string) []string {
	var outputs []string

	for _, edge := range dag.Edges {
		if len(edge) == 2 && edge[0] == nodeID {
			outputs = append(outputs, edge[1])
		}
	}

	return outputs
}

// ValidateDAG valida que el DAG sea correcto
func ValidateDAG(dag models.DAG) error {
	// Verificar que todos los nodos referenciados en edges existen
	nodeMap := make(map[string]bool)
	for _, node := range dag.Nodes {
		if node.ID == "" {
			return fmt.Errorf("node has empty ID")
		}
		nodeMap[node.ID] = true
	}

	for _, edge := range dag.Edges {
		if len(edge) != 2 {
			return fmt.Errorf("edge must have exactly 2 elements: %v", edge)
		}

		if !nodeMap[edge[0]] {
			return fmt.Errorf("edge references non-existent node: %s", edge[0])
		}
		if !nodeMap[edge[1]] {
			return fmt.Errorf("edge references non-existent node: %s", edge[1])
		}
	}

	// Intentar ordenar topológicamente para verificar que no hay ciclos
	_, err := TopologicalSort(dag)
	if err != nil {
		return fmt.Errorf("invalid DAG: %w", err)
	}

	return nil
}
