# Guía de Inicio Rápido

## 🚀 Inicio en 5 Minutos

### 1. Compilar

```powershell
.\scripts\build.ps1
```

O manualmente:
```powershell
go mod download
go build -o bin/master.exe ./cmd/master
go build -o bin/worker.exe ./cmd/worker
go build -o bin/client.exe ./cmd/client
```

### 2. Iniciar Cluster

```powershell
.\scripts\start-local-cluster.ps1
```

Esto iniciará:
- 1 Master en puerto 8000
- 3 Workers en puertos 8001, 8002, 8003

### 3. Ejecutar WordCount

```powershell
.\bin\client.exe submit examples\wordcount.json
```

### 4. Ver Resultados

El cliente mostrará el Job ID. Úsalo para ver el estado:

```powershell
.\bin\client.exe status <job-id>
```

Una vez completado (status: SUCCEEDED):

```powershell
.\bin\client.exe results <job-id>
```

## 📝 Comandos Útiles

```powershell
# Listar todos los jobs
.\bin\client.exe list

# Ver workers activos
.\bin\client.exe workers

# Ver métricas del sistema
.\bin\client.exe metrics

# Ejecutar demo completo
.\scripts\demo.ps1
```

## 🐳 Usar Docker

```powershell
# Iniciar cluster en Docker
docker-compose up -d

# Ver logs
docker-compose logs -f

# Detener
docker-compose down
```

## 🧪 Probar

```powershell
# Pruebas unitarias
go test ./internal/...

# Test de integración
go test ./...
```

## 🎯 Casos de Uso

### WordCount
Cuenta frecuencia de palabras en archivos de texto.

```powershell
.\bin\client.exe submit examples\wordcount.json
```

### Filter y Map
Filtra y transforma datos.

```powershell
.\bin\client.exe submit examples\filter.json
```

## 🐛 Troubleshooting

**Error: "no workers available"**
- Asegúrate de que los workers estén corriendo
- Verifica con: `.\bin\client.exe workers`

**Error: "file not found"**
- Verifica que el archivo de datos exista en `data/`
- El path es relativo al worker

**Worker no se conecta**
- Verifica que el master esté corriendo
- Chequea el puerto del master (default: 8000)

## 📊 Monitoreo

Ver estado en tiempo real:

```powershell
# En una terminal, monitorear logs del master
# En otra terminal, enviar jobs y ver progreso
.\bin\client.exe status <job-id>
```

## 🎓 Conceptos Clave

1. **DAG**: Grafo de operadores
2. **Partition**: División de datos para paralelismo
3. **Stage**: Grupo de operadores que se ejecutan en secuencia
4. **Task**: Unidad de trabajo (operador + partición)
5. **Worker**: Nodo que ejecuta tareas
6. **Master**: Coordinador que planifica tareas

## 📚 Próximos Pasos

1. Lee el [README](../README.md) completo
2. Revisa la [Arquitectura](docs/architecture.md)
3. Explora los [ejemplos](examples/)
4. Crea tus propios jobs

---

¡Listo para procesar datos distribuidos! 🎉
