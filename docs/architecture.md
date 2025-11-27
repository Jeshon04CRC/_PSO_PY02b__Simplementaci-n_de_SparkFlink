# Documento de Arquitectura
## Batch DAG Engine - Motor de Procesamiento Distribuido

### 1. Visión General

Sistema de procesamiento batch distribuido que implementa un motor de ejecución de grafos acíclicos dirigidos (DAG) con múltiples operadores de transformación de datos.

### 2. Modelo de Procesos e Hilos

#### 2.1 Master (Coordinator)
- **Tipo**: Proceso independiente
- **Concurrencia**: Servidor HTTP con goroutines
- **Responsabilidades**:
  - Registro de workers
  - Recepción y validación de jobs
  - Planificación de tareas
  - Monitoreo de workers (heartbeats)
  - Gestión de estado global

#### 2.2 Workers (Executors)
- **Tipo**: Procesos independientes (1 por nodo)
- **Concurrencia**: Pool de goroutines configurables
- **Responsabilidades**:
  - Ejecución de operadores
  - Cache de particiones
  - Reporte de métricas
  - Heartbeats al master

### 3. Comunicación y Protocolos

#### 3.1 IPC/Redes
- **Protocolo**: HTTP/1.1 con JSON
- **Puertos**:
  - Master: 8000 (configurable)
  - Workers: 8001+ (configurable)

#### 3.2 API REST

**Master Endpoints:**
```
POST   /api/v1/workers/register          - Registro de worker
POST   /api/v1/workers/{id}/heartbeat    - Heartbeat
GET    /api/v1/workers                   - Listar workers
POST   /api/v1/jobs                      - Enviar job
GET    /api/v1/jobs/{id}                 - Estado del job
GET    /api/v1/jobs/{id}/results         - Resultados
GET    /api/v1/metrics                   - Métricas globales
```

**Worker Endpoints:**
```
POST   /tasks        - Recibir tarea
GET    /health       - Estado del worker
GET    /metrics      - Métricas del worker
```

### 4. Planificación

#### 4.1 Algoritmo de Planificación
- **Estrategia**: Round-robin con awareness de carga
- **Selección de Worker**:
  1. Filtrar workers con estado UP
  2. Seleccionar el worker con menor número de tareas activas
  3. En caso de empate, usar round-robin

#### 4.2 Ejecución de DAG
1. **Ordenamiento Topológico**: Dividir DAG en stages
2. **Ejecución Secuencial por Stage**: Completar stage antes de siguiente
3. **Paralelización Intra-Stage**: Tareas del mismo stage en paralelo

#### 4.3 Ejemplo de Ejecución
```
DAG: read → tokenize → map → reduce

Stages:
  Stage 0: [read]       (4 particiones)
  Stage 1: [tokenize]   (4 particiones)
  Stage 2: [map]        (4 particiones)
  Stage 3: [reduce]     (4 particiones)

Ejecución:
  1. Ejecutar Stage 0 en paralelo (4 tareas)
  2. Esperar completación
  3. Ejecutar Stage 1 en paralelo (4 tareas)
  ... y así sucesivamente
```

### 5. Gestión de Memoria

#### 5.1 Cache de Particiones
- **Estructura**: Hash map en memoria
- **Límite**: Configurable (default: 512MB)
- **Política**: LRU con spill a disco

#### 5.2 Spill a Disco
- **Trigger**: Cuando uso de memoria > límite
- **Ubicación**: `./tmp/spill/`
- **Formato**: JSON serializado
- **Recuperación**: Carga bajo demanda

#### 5.3 Estimación de Tamaño
```go
func estimateSize(partition Partition) uint64 {
    var size uint64
    for _, record := range partition {
        data, _ := json.Marshal(record)
        size += uint64(len(data))
    }
    return size
}
```

### 6. Sistema de Archivos

#### 6.1 Lectura
- **Formatos soportados**: CSV, JSONL
- **Estrategia**: División en particiones por round-robin
- **Glob patterns**: Soporte para wildcards (`data/*.csv`)

#### 6.2 Escritura
- **Ubicación**: `./tmp/results/{job_id}/{node_id}/`
- **Nomenclatura**: `partition-{id}.{format}`
- **Formatos**: CSV, JSONL

### 7. Tolerancia a Fallos

#### 7.1 Detección de Fallos
```
┌──────┐                    ┌──────┐
│Worker│                    │Master│
└──┬───┘                    └───┬──┘
   │    Heartbeat (cada 2s)     │
   │───────────────────────────>│
   │    OK                      │
   │<───────────────────────────│
   │                            │
   X  (Worker falla)            │
   │                            │
   │    (6s sin heartbeat)      │
   │                            │
   │                        [Timeout]
   │                            │
   │                     [Marca DOWN]
   │                            │
   │                   [Replanifica]
```

#### 7.2 Reintentos
- **Intentos máximos**: 3
- **Backoff**: Exponencial (2s * attempt)
- **Estados**: PENDING → RUNNING → RETRYING → SUCCEEDED/FAILED

#### 7.3 Replanificación
Cuando un worker cae:
1. Marcar worker como DOWN
2. Obtener tareas activas del worker
3. Cambiar estado a PENDING
4. Asignar a otro worker disponible

### 8. Coordinación Distribuida

#### 8.1 Heartbeats
- **Frecuencia**: 2 segundos
- **Timeout**: 6 segundos
- **Payload**: Active tasks, métricas

#### 8.2 Estado Compartido
```
Master mantiene:
├── Workers: map[workerID]*Worker
├── Jobs: map[jobID]*Job
└── Tasks: map[taskID]*Task

Consistencia:
- Mutex para acceso concurrente
- RWMutex para lecturas frecuentes
```

### 9. Operadores Implementados

#### 9.1 Transformaciones

**Map**: `record → record`
```go
Map(partition, "to_lower")
// "HELLO" → "hello"
```

**Filter**: `record → bool`
```go
Filter(partition, "has_text")
// Mantiene solo records con campo "text" no vacío
```

**FlatMap**: `record → []record`
```go
FlatMap(partition, "tokenize")
// "hello world" → ["hello", "world"]
```

#### 9.2 Agregaciones

**ReduceByKey**: `[]values → value`
```go
ReduceByKey(partition, "word", "sum")
// [("word", 1), ("word", 1)] → ("word", 2)
```

#### 9.3 I/O

**ReadCSV**: Lee y particiona CSV
**WriteOutput**: Escribe resultados

### 10. Métricas y Observabilidad

#### 10.1 Métricas por Job
- Total de tareas
- Tareas completadas/fallidas
- Progreso (%)
- Tiempo total

#### 10.2 Métricas por Worker
- Tareas activas
- Uso de memoria
- Latencia promedio
- Reintentos

#### 10.3 Logging Estructurado
```json
{
  "level": "info",
  "msg": "Task completed",
  "task_id": "abc-123",
  "duration": "234ms",
  "records": 1000
}
```

### 11. Flujo Completo de Ejecución

```
1. Cliente envía Job
   ↓
2. Master valida DAG
   ↓
3. Master crea Job (ACCEPTED)
   ↓
4. Master inicia ejecución (RUNNING)
   ↓
5. Ordenamiento topológico → Stages
   ↓
6. Para cada Stage:
   a. Crear tareas por partición
   b. Seleccionar workers
   c. Enviar tareas a workers
   d. Workers ejecutan operadores
   e. Workers guardan resultados
   f. Workers reportan completación
   g. Esperar todas las tareas
   ↓
7. Todas las stages completas
   ↓
8. Job marcado como SUCCEEDED
   ↓
9. Cliente puede obtener resultados
```

### 12. Decisiones de Diseño

#### 12.1 Por qué HTTP/JSON?
- **Simplicidad**: Fácil debug y testing
- **Portabilidad**: Funciona cross-platform
- **Herramientas**: curl, Postman para testing manual

#### 12.2 Por qué Goroutines?
- **Livianas**: Menor overhead que threads
- **Concurrencia**: Go scheduler maneja miles
- **Simplicidad**: Channels para comunicación

#### 12.3 Por qué Spill a Disco?
- **Prevención de OOM**: Evita quedarse sin memoria
- **Escalabilidad**: Procesar datasets > RAM
- **Recuperación**: Persistencia ante fallos

### 13. Limitaciones Conocidas

1. **Single Master**: Punto único de fallo
2. **No Persistencia**: Estado se pierde si master cae
3. **Shuffle Simplificado**: No optimizado para grandes volúmenes
4. **Join**: Solo hash join, no sort-merge join

### 14. Mejoras Futuras

- [ ] Master HA con Raft/Paxos
- [ ] Persistencia con etcd/SQLite
- [ ] Compression en network y storage
- [ ] Speculative execution
- [ ] Dynamic repartitioning
- [ ] Cost-based optimizer

---

**Versión**: 1.0  
**Fecha**: Noviembre 2025  
**Autores**: Proyecto PSO
