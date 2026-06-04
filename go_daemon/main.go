package main

import (
	"fmt"
	"log"
	"os/exec"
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

func main() {
	fmt.Println("=== Iniciando Daemon Gestor de Contenedores ===")

	startInfrastructure()
	setupCronjob()
	loadKernelModule()

	fmt.Println("===============================================")
	fmt.Println("Fase de inicialización completada.")

	// TODO: Aquí agregaremos el Loop principal de 20 a 60 segundos
	// para leer /proc, escribir en Valkey y eliminar contenedores.
}
