# 🚀 INSTRUCCIONES DE COMPILACIÓN Y EJECUCIÓN

## ⚠️ IMPORTANTE - Leer Primero

Este proyecto implementa un motor de procesamiento distribuido por lotes (Batch DAG) en Go. Sigue estos pasos en orden para compilar y ejecutar el sistema.

---

## 📋 PASO 1: Compilar el Proyecto

### Opción A: Compilación Manual (Recomendado)

```powershell
# 1. Descargar dependencias
go mod download
go mod tidy

# 2. Compilar los 3 ejecutables
go build -o bin\master.exe .\cmd\master
go build -o bin\worker.exe .\cmd\worker
go build -o bin\client.exe .\cmd\client
```

Si todo sale bien, verás los archivos en la carpeta `bin/`:
- ✅ `bin/master.exe`
- ✅ `bin/worker.exe`
- ✅ `bin/client.exe`

### Opción B: Script Automático

```powershell
.\scripts\build.ps1
```

**Nota**: Si el script falla, usa la Opción A (manual).

---

## ▶️ PASO 2: Iniciar el Cluster

**Necesitarás 4 terminales PowerShell abiertas simultáneamente.**

### Terminal 1️⃣ - Iniciar Master

```powershell
cd C:\Users\jesho\Desktop\_PSO_PY02b__Simplementaci-n_de_SparkFlink
.\bin\master.exe --port 8000
```

Verás logs como:
```
{"level":"info","msg":"Master server starting on :8000"}
```

**✅ DEJA ESTA TERMINAL ABIERTA**

---

### Terminal 2️⃣ - Iniciar Worker 1

**Abre una NUEVA terminal PowerShell:**

```powershell
cd C:\Users\jesho\Desktop\_PSO_PY02b__Simplementaci-n_de_SparkFlink
.\bin\worker.exe --id worker-1 --master http://localhost:8000 --port 8001
```

Verás:
```
{"level":"info","msg":"Worker worker-1 starting on :8001"}
{"level":"info","msg":"Registered with master successfully"}
```

**✅ DEJA ESTA TERMINAL ABIERTA**

---

### Terminal 3️⃣ - Iniciar Worker 2

**Abre otra terminal:**

```powershell
cd C:\Users\jesho\Desktop\_PSO_PY02b__Simplementaci-n_de_SparkFlink
.\bin\worker.exe --id worker-2 --master http://localhost:8000 --port 8002
```

**✅ DEJA ESTA TERMINAL ABIERTA**

---

### Terminal 4️⃣ - Iniciar Worker 3

**Abre otra terminal:**

```powershell
cd C:\Users\jesho\Desktop\_PSO_PY02b__Simplementaci-n_de_SparkFlink
.\bin\worker.exe --id worker-3 --master http://localhost:8000 --port 8003
```

**✅ DEJA ESTA TERMINAL ABIERTA**

---

### 🎯 Alternativa: Script Automático

Si prefieres, puedes usar el script (aunque manual es mejor para debugging):

```powershell
.\scripts\start-local-cluster.ps1
```

Esto iniciará:
- Master en http://localhost:8000
- Worker 1 en http://localhost:8001
- Worker 2 en http://localhost:8002
- Worker 3 en http://localhost:8003

---

## ✅ PASO 3: Verificar que el Cluster Funciona

**Abre una 5ta terminal (o usa cualquiera de las 4 anteriores):**

```powershell
cd C:\Users\jesho\Desktop\_PSO_PY02b__Simplementaci-n_de_SparkFlink

# Ver workers registrados
.\bin\client.exe workers
```

**Deberías ver algo como:**
```
Workers (3 total)
══════════════════════════════════════════════════════════════
  [worker-1] http://localhost:8001 - UP (Active: 0)
  [worker-2] http://localhost:8002 - UP (Active: 0)
  [worker-3] http://localhost:8003 - UP (Active: 0)
```

Si ves los 3 workers con estado **UP**, ¡todo funciona! ✅

---

## 🎯 PASO 4: Ejecutar un Job de Prueba (WordCount)

```powershell
# Enviar el job
.\bin\client.exe submit examples\wordcount.json
```

**Salida esperada:**
```
✓ Job submitted successfully!
  Job ID: f539c60f-30dc-4b6b-87ca-fcd214a7a191
  Name: wordcount-example
  Status: ACCEPTED
```

**📝 COPIA EL JOB ID** (lo necesitarás en el siguiente paso)

---

## 📊 PASO 5: Monitorear el Job

```powershell
# Ver estado del job (reemplaza <job-id> con el ID que copiaste)
.\bin\client.exe status <job-id>
```

**Salida esperada:**
```
Job Status
══════════════════════════════════════
  ID:       f539c60f-30dc-4b6b-87ca-fcd214a7a191
  Name:     wordcount-example
  Status:   SUCCEEDED
  Progress: 100.0%
```

El comando monitorea automáticamente hasta que el job complete.

---

## 📁 PASO 6: Ver Resultados

```powershell
# Ver resultados del job
.\bin\client.exe results <job-id>
```

O busca los archivos manualmente:
```powershell
# Listar archivos generados
Get-ChildItem tmp\results\<job-id> -Recurse

# Ver contenido de un archivo
Get-Content tmp\results\<job-id>\aggregate\partition-0.jsonl
```

---

## 📈 PASO 7: Ver Métricas del Sistema

```powershell
# Métricas generales
.\bin\client.exe metrics

# Estado de salud
Invoke-RestMethod http://localhost:8000/api/v1/health
```

---

## 🛑 PASO 8: Detener el Cluster

Cuando termines, detén todos los procesos:

```powershell
# En PowerShell
Get-Process -Name "master","worker" | Stop-Process
```

O simplemente presiona **Ctrl+C** en cada una de las 4 terminales.

---

## 🎬 RESUMEN RÁPIDO (Para tu Video)

```powershell
# 1. COMPILAR
go build -o bin\master.exe .\cmd\master
go build -o bin\worker.exe .\cmd\worker
go build -o bin\client.exe .\cmd\client

# 2. ABRIR 4 TERMINALES Y EJECUTAR:
# Terminal 1: .\bin\master.exe --port 8000
# Terminal 2: .\bin\worker.exe --id worker-1 --master http://localhost:8000 --port 8001
# Terminal 3: .\bin\worker.exe --id worker-2 --master http://localhost:8000 --port 8002
# Terminal 4: .\bin\worker.exe --id worker-3 --master http://localhost:8000 --port 8003

# 3. EN UNA 5TA TERMINAL:
.\bin\client.exe workers                           # Verificar cluster
.\bin\client.exe submit examples\wordcount.json    # Enviar job
.\bin\client.exe status <job-id>                   # Ver progreso
.\bin\client.exe results <job-id>                  # Ver resultados
.\bin\client.exe metrics                           # Ver métricas
```

---

## 🐳 ALTERNATIVA: Usar Docker (Opcional)

Si tienes Docker instalado:

```powershell
# Iniciar cluster
docker-compose up -d

# Ver logs
docker-compose logs -f

# Enviar job (desde Windows)
.\bin\client.exe submit examples\wordcount.json

# Detener
docker-compose down
```

---

## 🐛 SOLUCIÓN DE PROBLEMAS

### ❌ Error: "no workers available"

**Problema**: Los workers no están registrados

**Solución**:
1. Verifica que el master esté corriendo primero
2. Espera 5 segundos después de iniciar los workers
3. Verifica con: `.\bin\client.exe workers`

---

### ❌ Error: "connection refused"

**Problema**: El master no está corriendo

**Solución**:
1. Inicia el master primero: `.\bin\master.exe --port 8000`
2. Verifica: `Invoke-RestMethod http://localhost:8000/api/v1/health`
3. Deberías ver: `{"status":"healthy","workers":0,"jobs":0}`

---

### ❌ Workers no aparecen en la lista

**Problema**: Error en el registro o heartbeats

**Solución**:
1. Revisa los logs del master (en su terminal)
2. Busca mensajes: `"Worker registered"`
3. Verifica que la URL del master sea correcta
4. Asegúrate de que no haya firewall bloqueando

---

### ❌ Job queda en estado PENDING

**Problema**: No hay workers disponibles

**Solución**:
1. Ejecuta: `.\bin\client.exe workers`
2. Asegúrate de que al menos 1 worker esté en estado **UP**
3. Si no hay workers, reinicia el cluster

---

### ✅ Verificación Rápida

```powershell
# Debe mostrar: {"status":"healthy","workers":3,"jobs":0}
Invoke-RestMethod http://localhost:8000/api/v1/health
```

Si ves `"workers":3`, todo está funcionando correctamente.

---

## 📚 COMANDOS DEL CLIENTE CLI

### Comandos Disponibles

| Comando | Descripción | Ejemplo |
|---------|-------------|---------|
| `submit` | Enviar un job | `.\bin\client.exe submit examples\wordcount.json` |
| `status` | Ver estado de un job | `.\bin\client.exe status <job-id>` |
| `results` | Ver resultados | `.\bin\client.exe results <job-id>` |
| `list` | Listar todos los jobs | `.\bin\client.exe list` |
| `workers` | Ver workers activos | `.\bin\client.exe workers` |
| `metrics` | Ver métricas del sistema | `.\bin\client.exe metrics` |

### Ejemplos de Uso

```powershell
# 1. Listar workers
.\bin\client.exe workers

# 2. Enviar job de WordCount
.\bin\client.exe submit examples\wordcount.json

# 3. Monitorear progreso (auto-actualiza)
.\bin\client.exe status f539c60f-30dc-4b6b-87ca-fcd214a7a191

# 4. Ver resultados
.\bin\client.exe results f539c60f-30dc-4b6b-87ca-fcd214a7a191

# 5. Listar todos los jobs ejecutados
.\bin\client.exe list

# 6. Ver métricas generales
.\bin\client.exe metrics
```

---

## 🔍 DEBUGGING Y LOGS

### Ver Logs del Master

El master imprime logs en formato JSON. Busca estos mensajes:

```json
{"level":"info","msg":"Worker registered","worker_id":"worker-1"}
{"level":"info","msg":"Job submitted","job_id":"..."}
{"level":"info","msg":"Task completed","task_id":"..."}
```

### Ver Logs de Workers

Los workers también imprimen logs. Busca:

```json
{"level":"info","msg":"Task received","task_id":"..."}
{"level":"info","msg":"Task completed successfully"}
```

### Simular Fallo de Worker (Para Demo de Tolerancia a Fallos)

```powershell
# Mientras un job está corriendo, mata un worker
Get-Process -Name "worker" | Select-Object -First 1 | Stop-Process

# El master detectará el fallo (timeout de heartbeat)
# y replanificará las tareas automáticamente
```

En los logs del master verás:
```json
{"level":"warn","msg":"Worker marked as DOWN","worker_id":"worker-1"}
{"level":"info","msg":"Rescheduling task","task_id":"..."}
```

## 📦 Estructura de Directorios Esperada

```
proyecto/
├── bin/              ← Se crea al compilar
│   ├── master.exe
│   ├── worker.exe
│   └── client.exe
├── tmp/              ← Se crea al ejecutar
│   ├── results/
│   └── spill/
├── cmd/
├── internal/
├── examples/
├── data/
├── scripts/
└── docs/
```

---

## 🎓 PARA LA ENTREGA Y VIDEO

### Guión Sugerido para el Video

1. **Mostrar estructura del proyecto**
   ```powershell
   tree /F
   ```

2. **Compilar los binarios**
   ```powershell
   go build -o bin\master.exe .\cmd\master
   go build -o bin\worker.exe .\cmd\worker
   go build -o bin\client.exe .\cmd\client
   ```

3. **Iniciar el cluster** (4 terminales)
   - Master en puerto 8000
   - 3 Workers en puertos 8001-8003

4. **Verificar cluster**
   ```powershell
   .\bin\client.exe workers
   ```

5. **Ejecutar WordCount**
   ```powershell
   .\bin\client.exe submit examples\wordcount.json
   ```

6. **Monitorear progreso**
   ```powershell
   .\bin\client.exe status <job-id>
   ```

7. **Mostrar resultados**
   ```powershell
   Get-ChildItem tmp\results\<job-id> -Recurse
   Get-Content tmp\results\<job-id>\aggregate\partition-0.jsonl
   ```

8. **Demostrar tolerancia a fallos** (opcional)
   ```powershell
   # Matar un worker durante un job
   Get-Process -Name "worker" | Select-Object -First 1 | Stop-Process
   ```

9. **Ver métricas finales**
   ```powershell
   .\bin\client.exe metrics
   ```

---

## 💡 TIPS IMPORTANTES

### ✅ Orden de Inicio
1. **SIEMPRE** inicia el master primero
2. Luego inicia los workers (orden no importa)
3. Espera 5 segundos antes de enviar jobs

### ✅ Archivos Importantes
- **Resultados**: `tmp/results/<job-id>/`
- **Spill**: `tmp/spill/` (si la memoria se llena)
- **Logs**: En cada terminal (stdout)

### ✅ Para Limpiar
```powershell
# Detener procesos
Get-Process -Name "master","worker" | Stop-Process

# Limpiar archivos generados
Remove-Item -Recurse -Force bin, tmp
```

### ✅ Conceptos de SO Implementados

| Concepto | Implementación |
|----------|----------------|
| **Procesos** | Master + Workers (4 procesos independientes) |
| **Hilos** | Pool de goroutines (4 por worker) |
| **IPC/Red** | HTTP/JSON REST API |
| **Planificación** | Round-robin con awareness de carga |
| **Memoria** | Cache con límite + spill a disco |
| **Sistema de Archivos** | Lectura CSV, escritura JSONL particionada |
| **Coordinación** | Heartbeats, timeouts, replanificación |

---

## ✅ CHECKLIST DE VERIFICACIÓN

Antes de entregar, verifica que:

- [ ] Compilación exitosa (3 .exe generados)
- [ ] Master inicia sin errores
- [ ] 3 Workers se registran correctamente
- [ ] Health endpoint responde
- [ ] Job WordCount se ejecuta y completa
- [ ] Resultados se generan en tmp/results/
- [ ] Cliente CLI funciona correctamente
- [ ] Documentación completa (README, Architecture)
- [ ] Video demuestra todos los componentes

---

## 📁 ESTRUCTURA FINAL

```
proyecto/
├── bin/                    ← Binarios compilados
│   ├── master.exe
│   ├── worker.exe
│   └── client.exe
├── tmp/                    ← Generado en tiempo de ejecución
│   ├── results/            ← Resultados de jobs
│   └── spill/              ← Spill de memoria
├── cmd/                    ← Código fuente de ejecutables
├── internal/               ← Lógica de negocio
├── examples/               ← Jobs de ejemplo
├── data/                   ← Datasets de prueba
├── scripts/                ← Scripts de automatización
├── docs/                   ← Documentación
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
└── README.md
```

---

**¡Sistema completo y funcional!** 🎉

Para cualquier duda, revisa:
- `README.md` - Visión general del proyecto
- `docs/architecture.md` - Arquitectura detallada
- `docs/quickstart.md` - Guía rápida
- `PROYECTO_COMPLETADO.md` - Estado final

**Instituto Tecnológico de Costa Rica**  
**Principios de Sistemas Operativos - Proyecto 2**  
**Motor de Procesamiento Distribuido - Ruta A (Batch DAG)**
