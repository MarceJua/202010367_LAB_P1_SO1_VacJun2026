package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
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
	} else {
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

var ctx = context.Background()

func main() {
	fmt.Println("=== Iniciando Daemon Gestor de Contenedores ===")

	startInfrastructure()
	setupCronjob()
	loadKernelModule()

	fmt.Println("===============================================")
	fmt.Println("Fase de inicialización completada. Conectando a Valkey...")

	// Configurar conexión a Valkey (puerto 6379 por defecto)
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // Sin contraseña
		DB:       0,
	})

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
		if err != nil {
			log.Printf("Error escribiendo en Valkey: %v\n", err)
		} else {
			fmt.Println("Datos de telemetría guardados en Valkey correctamente.")
		}

		// TODO: Análisis para la gestión y eliminación de contenedores
	}
}
