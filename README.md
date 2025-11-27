# Batch DAG Engine

Motor de procesamiento distribuido batch desde cero en Go - Implementación académica de conceptos de Sistemas Operativos.

## 🎯 Características

- **Procesamiento Batch Distribuido**: DAG de operadores (map, filter, flat_map, reduce_by_key, join)
- **Coordinación Distribuida**: Master/Worker con heartbeats y recuperación de fallos
- **Tolerancia a Fallos**: Detección de workers caídos, reintentos automáticos, replanificación
- **Gestión de Memoria**: Cache con spill a disco cuando excede límites
- **Planificación Inteligente**: Round-robin con awareness de carga
- **API REST**: Cliente CLI para envío y consulta de jobs
- **Observabilidad**: Métricas, logs estructurados, monitoreo en tiempo real

## 📋 Requisitos

- Go 1.21+
- Make (opcional)
- Docker & Docker Compose (opcional)

## 🚀 Inicio Rápido

### 1. Compilar

```powershell
make build
```

O manualmente:
```powershell
go build -o bin/master.exe ./cmd/master
go build -o bin/worker.exe ./cmd/worker
go build -o bin/client.exe ./cmd/client
```

### 2. Iniciar Cluster Local

**Opción A: Script automático**
```powershell
.\scripts\start-local-cluster.ps1
```

**Opción B: Manual**
```powershell
# Terminal 1 - Master
.\bin\master.exe --port 8000

# Terminal 2 - Worker 1
.\bin\worker.exe --id worker-1 --master http://localhost:8000 --port 8001

# Terminal 3 - Worker 2
.\bin\worker.exe --id worker-2 --master http://localhost:8000 --port 8002

# Terminal 4 - Worker 3
.\bin\worker.exe --id worker-3 --master http://localhost:8000 --port 8003
```

### 3. Ejecutar un Job

```powershell
# Enviar WordCount job
.\bin\client.exe submit examples\wordcount.json

# Ver estado
.\bin\client.exe status <job-id>

# Ver resultados
.\bin\client.exe results <job-id>
```

## 🐳 Docker

```powershell
# Iniciar cluster
docker-compose up --build

# En otra terminal, enviar job
.\bin\client.exe submit examples\wordcount.json

# Detener
docker-compose down
```

## 📖 Arquitectura

### Componentes

1. **Master/Coordinator**
   - Registro y monitoreo de workers (heartbeats cada 2s)
   - Recepción y validación de jobs
   - Planificación de tareas (round-robin + carga)
   - Persistencia de estado
   - API REST

2. **Workers**
   - Pool de goroutines para ejecución paralela
   - Cache de particiones con spill a disco
   - Ejecución de operadores
   - Reporte de métricas

3. **Cliente CLI**
   - Envío de jobs
   - Consulta de estado
   - Visualización de resultados

### Operadores Soportados

| Operador | Descripción | Ejemplo |
|----------|-------------|---------|
| `read_csv` | Lee archivos CSV | `"op": "read_csv", "path": "data/*.csv"` |
| `read_jsonl` | Lee archivos JSONL | `"op": "read_jsonl", "path": "data/*.jsonl"` |
| `map` | Transforma cada record | `"op": "map", "fn": "to_lower"` |
| `filter` | Filtra records | `"op": "filter", "predicate": "has_text"` |
| `flat_map` | Expande records | `"op": "flat_map", "fn": "tokenize"` |
| `reduce_by_key` | Agrupa y reduce | `"op": "reduce_by_key", "key_field": "word", "fn": "sum"` |

## 📝 Ejemplo de Job

```json
{
  "name": "wordcount",
  "parallelism": 4,
  "dag": {
    "nodes": [
      {
        "id": "read",
        "op": "read_csv",
        "path": "data/sample.csv",
        "partitions": 4
      },
      {
        "id": "tokenize",
        "op": "flat_map",
        "fn": "tokenize"
      },
      {
        "id": "lower",
        "op": "map",
        "fn": "to_lower"
      },
      {
        "id": "count",
        "op": "reduce_by_key",
        "key_field": "word",
        "fn": "sum"
      }
    ],
    "edges": [
      ["read", "tokenize"],
      ["tokenize", "lower"],
      ["lower", "count"]
    ]
  }
}
```

## 🧪 Pruebas

```powershell
# Pruebas unitarias
go test ./...

# Demo completo
.\scripts\demo.ps1
```

## 📊 Métricas y Observabilidad

```powershell
# Ver métricas del sistema
.\bin\client.exe metrics

# Ver workers activos
.\bin\client.exe workers

# Listar todos los jobs
.\bin\client.exe list
```

## 🎓 Conceptos de SO Implementados

1. **Procesos/Hilos**: Master y Workers como procesos independientes, pool de goroutines
2. **IPC/Redes**: HTTP/JSON para comunicación inter-nodo
3. **Planificación**: Round-robin con awareness de carga
4. **Memoria**: Cache con spill automático a disco
5. **Sistema de Archivos**: Lectura/escritura CSV y JSONL
6. **Coordinación Distribuida**: Heartbeats, replanificación, estado compartido

## 🐛 Tolerancia a Fallos

- **Detección**: Heartbeats cada 2s, timeout de 6s
- **Reintentos**: Máximo 3 intentos con backoff exponencial
- **Replanificación**: Reasignación automática de tareas
- **Idempotencia**: Task Attempt ID único

## 📂 Estructura del Proyecto

```
.
├── cmd/                 # Ejecutables (master, worker, client)
├── internal/
│   ├── coordinator/     # Lógica del master
│   ├── executor/        # Lógica del worker
│   ├── models/          # Estructuras de datos
│   ├── operators/       # Operadores (map, filter, etc.)
│   ├── scheduler/       # Planificador y DAG
│   └── storage/         # Cache y almacenamiento
├── examples/            # Jobs de ejemplo
├── data/                # Datasets
├── scripts/             # Scripts PowerShell
└── docker-compose.yml
```

## 🤝 Uso de IA

Proyecto desarrollado con asistencia de GitHub Copilot para generación de código boilerplate y documentación.

## 📄 Licencia

Proyecto académico - Instituto Tecnológico de Costa Rica

---

**Motor de Procesamiento Distribuido desde Cero - Ruta A (Batch DAG)**