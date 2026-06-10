package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

)

// runCommand es una función auxiliar para ejecutar comandos en la terminal de Linux
func runCommand(command string) error {
	cmd := exec.Command("bash", "-c", command)
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("error ejecutando comando [%s]: %v", command, err)
	}
	return nil
}

// 1. Inicializar Grafana y Valkey
func startInfrastructure() {
	fmt.Println("[1/3] Iniciando Grafana y Valkey con Docker Compose...")
	// Asumimos que ejecutaremos el binario de Go desde la carpeta go_daemon
	err := runCommand("docker compose -f ../grafana_setup/docker-compose.yml up -d")
	if err != nil {
		log.Printf("Advertencia: %v\n", err)
	} else {
		fmt.Println("  -> Infraestructura levantada exitosamente.")
	}
}

// 2. Configurar el Cronjob
func setupCronjob() {
	fmt.Println("[2/3] Configurando el Cronjob cada 2 minutos...")

	// La ruta absoluta del script
	scriptPath := "/home/marcelo/202010367_LAB_SO1_VacJun2026/bash_scripts/generador.sh"

	// Este comando lee el crontab actual, agrega la nueva tarea y lo vuelve a guardar
	cronCmd := fmt.Sprintf(`(crontab -l 2>/dev/null | grep -v "%s"; echo "*/2 * * * * %s") | crontab -`, scriptPath, scriptPath)

	err := runCommand(cronCmd)
	if err != nil {
		log.Printf("Advertencia: %v\n", err)
		fmt.Println("  -> Cronjob configurado exitosamente.")
	}
}

// 3. Cargar el Módulo de Kernel
func loadKernelModule() {
	fmt.Println("[3/3] Cargando el módulo de kernel...")
	// Usamos sudo para cargar el archivo .ko
	err := runCommand("sudo insmod ../kernel_module/modulo.ko 2>/dev/null || echo 'El modulo ya esta cargado'")
	if err != nil {
		log.Printf("Advertencia al cargar módulo: %v\n", err)
	} else {
		fmt.Println("  -> Módulo cargado en el kernel.")
	}
}

// 4 Levantar los 5 contenedores fijos obligatorios
func spawnBaseContainers() {
	fmt.Println("[+] Generando los 5 contenedores base fijos (3 Bajos, 2 Altos)...")

	// Crear 3 de bajo consumo
	for i := 0; i < 3; i++ {
		runCommand("docker run -d alpine sleep 240")
	}

	// Crear 2 de alto consumo
	for i := 0; i < 2; i++ {
		runCommand("docker run -d roldyoran/go-client")
	}

	fmt.Println("  -> Contenedores base creados exitosamente.")
}

// 5. Finalización del servicio: Eliminar el cronjob de forma segura
func cleanupCronjob() {
	fmt.Println("\n=== Capturando señal de salida ===")
	fmt.Println("[5/5] Finalizando servicio: Eliminando cronjob para evitar sobrecarga...")
	scriptPath := "/home/marcelo/202010367_LAB_SO1_VacJun2026/bash_scripts/generador.sh"
	cleanupCmd := fmt.Sprintf(`crontab -l 2>/dev/null | grep -v "%s" | crontab -`, scriptPath)
	err := runCommand(cleanupCmd)
	if err != nil {
		log.Printf("  Error al limpiar el cronjob: %v\n", err)
	} else {
		fmt.Println("  -> Cronjob removido del sistema operativo exitosamente.")
	}
}

// Estructuras para deserializar el JSON de /proc
type Process struct {
	PID         int     `json:"PID"`
	Name        string  `json:"Name"`
	Cmdline     string  `json:"Cmdline"`
	VSZ         int     `json:"vsz"`
	RSS         int     `json:"rss"`
	MemoryUsage float64 `json:"Memory_Usage"`
	CPUUsage    float64 `json:"CPU_Usage"`
}

type Telemetry struct {
	Totalram  int       `json:"Totalram"`
	Freeram   int       `json:"Freeram"`
	Procs     int       `json:"Procs"`
	Processes []Process `json:"Processes"`
}

// Estructura auxiliar para cruzar Docker con /proc
type DockerContainer struct {
	ID       string
	Image    string
	Command  string
	Type     string // "Alto" o "Bajo"
	ProcInfo Process
}

func gestionarContenedores(tel Telemetry, rdb *redis.Client) {
	fmt.Println("  [Analizando reglas de negocio para contenedores...]")

	// 1. Obtener contenedores activos desde Docker (ID|Image|Command|PID)
	out, err := exec.Command("bash", "-c", `docker ps --format "{{.ID}}|{{.Image}}|{{.Command}}" | grep -v "grafana" | grep -v "valkey"`).Output()
	if err != nil {
		log.Printf("  Error obteniendo contenedores (o no hay contenedores): %v\n", err)
		return
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var activos []DockerContainer
	countAlto := 0
	countBajo := 0

	// 2. Mapear contenedores y clasificarlos
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) >= 3 {
			id := parts[0]
			image := parts[1]
			command := strings.Trim(parts[2], "\"")

			// Clasificar el tipo basado en la imagen/comando
			tipo := "Bajo"
			if strings.Contains(image, "go-client") || strings.Contains(command, "bc") {
				tipo = "Alto"
				countAlto++
			} else {
				countBajo++
			}

			// Buscar su PID en Docker para cruzarlo con el JSON del Kernel
			pidOut, _ := exec.Command("bash", "-c", fmt.Sprintf("docker inspect -f '{{.State.Pid}}' %s", id)).Output()
			pidStr := strings.TrimSpace(string(pidOut))
			pid, _ := strconv.Atoi(pidStr)

			// Buscar las métricas de este PID en el JSON que leímos de /proc
			var metrics Process
			for _, p := range tel.Processes {
				if p.PID == pid {
					metrics = p
					break
				}
			}

			activos = append(activos, DockerContainer{
				ID:       id,
				Image:    image,
				Command:  command,
				Type:     tipo,
				ProcInfo: metrics,
			})
		}
	}

	// 3. Evaluar si es necesario eliminar
	// Solo eliminaremos si tenemos MÁS del mínimo requerido por el enunciado
	if countAlto <= 2 && countBajo <= 3 {
		fmt.Printf("  Estado estable. Contenedores Alto: %d/2, Bajo: %d/3. No se elimina ninguno.\n", countAlto, countBajo)
		return
	}

	// 4. ORDENAMIENTO ESTRICTO SEGÚN EL ENUNCIADO
	// Uso de RAM -> VSZ -> RSS -> Uso de CPU
	sort.Slice(activos, func(i, j int) bool {
		if activos[i].ProcInfo.MemoryUsage != activos[j].ProcInfo.MemoryUsage {
			return activos[i].ProcInfo.MemoryUsage > activos[j].ProcInfo.MemoryUsage
		}
		if activos[i].ProcInfo.VSZ != activos[j].ProcInfo.VSZ {
			return activos[i].ProcInfo.VSZ > activos[j].ProcInfo.VSZ
		}
		if activos[i].ProcInfo.RSS != activos[j].ProcInfo.RSS {
			return activos[i].ProcInfo.RSS > activos[j].ProcInfo.RSS
		}
		return activos[i].ProcInfo.CPUUsage > activos[j].ProcInfo.CPUUsage
	})

	// 5. Ejecutar eliminación protegiendo las restricciones
	for _, c := range activos {
		// Verificar si al eliminar este contenedor violamos la restricción
		if c.Type == "Alto" && countAlto <= 2 {
			continue // No podemos eliminarlo, pasamos al siguiente candidato
		}
		if c.Type == "Bajo" && countBajo <= 3 {
			continue // No podemos eliminarlo, pasamos al siguiente candidato
		}

		// Si pasa las validaciones, procedemos a eliminar al mayor consumidor
		fmt.Printf("  [ACCION] Eliminando contenedor %s (Tipo: %s) por alto consumo: RAM=%.2f%%, VSZ=%d, CPU=%.2f%%\n", 
			c.ID, c.Type, c.ProcInfo.MemoryUsage, c.ProcInfo.VSZ, c.ProcInfo.CPUUsage)

		err := runCommand(fmt.Sprintf("docker rm -f %s", c.ID))
		if err != nil {
			fmt.Printf("  Error eliminando contenedor %s: %v\n", c.ID, err)
		} else {
			rdb.Incr(ctx, "telemetria:eliminados")
			// Restamos del contador para las siguientes validaciones del loop
			if c.Type == "Alto" {
				countAlto--
			} else {
				countBajo--
			}
			// En este ejemplo, eliminamos solo 1 excedente por ciclo de monitoreo
			break
		}
	}
}

var ctx = context.Background()

func main() {
	fmt.Println("=== Iniciando Daemon Gestor de Contenedores ===")

	startInfrastructure()
	setupCronjob()
	loadKernelModule()
	spawnBaseContainers()

	fmt.Println("===============================================")
	fmt.Println("Fase de inicialización completada. Conectando a Valkey...")

	// Configurar conexión a Valkey (puerto 6379 por defecto)
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // Sin contraseña
		DB:       0,
	})

	//Inicializar el contador a 0 una unica vez al arrancar
	rdb.Set(ctx, "telemetria:eliminados", 0, 0)

	// Captura asíncrona de señales de finalización (Ctrl+C o SIGTERM)
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigs
		cleanupCronjob()
		os.Exit(0)
	}()

	// Loop principal (Ejecución configurada a 20 segundos)
	for {
		time.Sleep(20 * time.Second)
		fmt.Println("\n--- Iniciando ciclo de monitoreo ---")

		// 1. Lectura del archivo en /proc
		data, err := os.ReadFile("/proc/continfo_pr1_so1_202010367")
		if err != nil {
			log.Printf("Error leyendo /proc: %v\n", err)
			continue
		}

		// 2. Deserialización del contenido
		var tel Telemetry
		err = json.Unmarshal(data, &tel)
		if err != nil {
			log.Printf("Error parseando JSON: %v\n", err)
			continue
		}

		fmt.Printf("Lectura exitosa: RAM Total: %d, RAM Libre: %d, Procesos Totales: %d\n", tel.Totalram, tel.Freeram, tel.Procs)

		// 3. Almacenamiento en Valkey
		// Usamos el timestamp actual como clave para guardar el historial
		timestamp := time.Now().Format(time.RFC3339)
		err = rdb.Set(ctx, "telemetry:"+timestamp, string(data), 0).Err()
		// Guardamos la foto actual para grafana
		rdb.Set(ctx, "telemetria:actual", string(data), 0)

		// Crear un flujo de historial (Stream) para la gráfica Time Series
		rdb.XAdd(ctx, &redis.XAddArgs{
			Stream: "telemetria:historial_ram",
			MaxLen: 100, // Guarda los últimos 100 puntos para no saturar la RAM
			Values: map[string]interface{}{
				"Totalram": tel.Totalram,
				"Freeram":  tel.Freeram,
			},
		})

		// ==========================================
		// PREPARAR DATOS PARA GRAFANA (PIE CHARTS Y CONTADOR)
		// ==========================================

		// 0. Crear una lista filtrada SOLO con procesos que parezcan contenedores
		var procsFiltrados []Process
		for _, p := range tel.Processes {
			cmd := strings.ToLower(p.Cmdline)
			name := strings.ToLower(p.Name)
			
			// Filtro muy específico para Docker (go-client, bc, sleep, sh)
			if strings.Contains(cmd, "client") || strings.Contains(cmd, "bc") || strings.Contains(cmd, "sleep") ||
				strings.Contains(name, "client") || strings.Contains(name, "sh") || strings.Contains(name, "bc") || strings.Contains(name, "sleep") {
				procsFiltrados = append(procsFiltrados, p)
			}
		}

		// Inicializamos diccionarios vacíos por si no hay contenedores
		top5RAM := make(map[string]float64)
		top5CPU := make(map[string]float64)

		// Solo procesamos si encontramos contenedores en este ciclo
		if len(procsFiltrados) > 0 {
			// 1. Ordenar procesos FILTRADOS por RAM y sacar el Top 5
			procsRAM := append([]Process(nil), procsFiltrados...)
			sort.Slice(procsRAM, func(i, j int) bool {
				return procsRAM[i].MemoryUsage > procsRAM[j].MemoryUsage
			})

			for i := 0; i < 5 && i < len(procsRAM); i++ {
				label := fmt.Sprintf("%d - %s", procsRAM[i].PID, procsRAM[i].Name)
				top5RAM[label] = procsRAM[i].MemoryUsage
			}

			// 2. Ordenar procesos FILTRADOS por CPU y sacar el Top 5
			procsCPU := append([]Process(nil), procsFiltrados...)
			sort.Slice(procsCPU, func(i, j int) bool {
				return procsCPU[i].CPUUsage > procsCPU[j].CPUUsage
			})

			for i := 0; i < 5 && i < len(procsCPU); i++ {
				label := fmt.Sprintf("%d - %s", procsCPU[i].PID, procsCPU[i].Name)
				top5CPU[label] = procsCPU[i].CPUUsage
			}
		}

		// 3. Enviar a Valkey (Si el map está vacío, enviará '{}', limpiando Grafana)
		jsonRAM, _ := json.Marshal(top5RAM)
		jsonCPU, _ := json.Marshal(top5CPU)
		rdb.Set(ctx, "telemetria:top5_ram", string(jsonRAM), 0)
		rdb.Set(ctx, "telemetria:top5_cpu", string(jsonCPU), 0)

		// ==========================================

		if err != nil {
			log.Printf("Error escribiendo en Valkey: %v\n", err)
		} else {
			fmt.Println("Datos de telemetría guardados en Valkey correctamente.")
		}

		// 4. Análisis para la gestión y eliminación de contenedores
		gestionarContenedores(tel, rdb)
	}
}
