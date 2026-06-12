# **Manual Técnico: Gestor y Telemetría de Contenedores**

**Universidad de San Carlos de Guatemala (USAC)**

**Facultad de Ingeniería - Sistemas Operativos 1**

**Elaborado por:** Marcelo Andre Juarez Alfaro - 202010367

## **1. Introducción y Arquitectura del Sistema**

El presente proyecto implementa una solución integral de telemetría y orquestación autónoma para entornos basados en Linux. Su objetivo principal es la monitorización proactiva de recursos a nivel de kernel y la gestión inteligente de contenedores Docker, garantizando la estabilidad del sistema anfitrión frente a cargas de trabajo variables.

La arquitectura del sistema ha sido diseñada bajo un enfoque modular y desacoplado, dividiéndose en cuatro componentes o capas principales que interactúan en tiempo real:

1. **Capa de Generación de Carga (Stress Testing):** Un script en Bash (generador.sh), automatizado mediante el programador de tareas cron de Linux, inyecta estrés al sistema desplegando contenedores aleatorios de alto y bajo consumo (imágenes alpine y go-client). Esto simula un entorno de producción con fluctuaciones constantes de recursos.
2. **Capa de Sensado de Bajo Nivel (Kernel Module):** Un módulo de kernel escrito en C (modulo.c) que se inyecta dinámicamente en el sistema operativo. Este componente accede directamente a las estructuras de datos internas del kernel (como task_struct y mm_struct) para recolectar métricas precisas de memoria virtual (VSZ), memoria residente (RSS) y uso de CPU de cada proceso. La telemetría capturada se expone hacia el espacio de usuario a través del sistema de archivos virtual en la ruta /proc/continfo_pr1_so1_202010367.
3. **Capa de Orquestación Lógica (Go Daemon):** Actuando como el "cerebro" del sistema, un servicio en segundo plano desarrollado en Go lee iterativamente (cada 20 segundos) el archivo virtual generado por el módulo de kernel. Este componente cruza las métricas obtenidas con los identificadores (PIDs) de los contenedores Docker activos, evalúa el estado de salud del sistema, aplica algoritmos de ordenamiento de prioridad (RAM > VSZ > RSS > CPU) y ejecuta acciones de mitigación (docker rm -f) para eliminar los contenedores que exceden las cuotas permitidas, protegiendo así la integridad de la máquina virtual.
4. **Capa de Persistencia y Visualización:** El orquestador en Go procesa la telemetría y almacena los históricos y contadores en una base de datos en memoria ultrarrápida (Valkey). Finalmente, un servidor de Grafana se conecta a Valkey mediante el plugin de Redis para renderizar cuadros de mando (Dashboards) interactivos, gráficos de pastel y series temporales que reflejan el estado del sistema en tiempo real.
<img width="2962" height="1762" alt="diagrama-sopes" src="https://github.com/user-attachments/assets/c29a444c-5e63-4b57-ae0d-35e9206fa61f" />


## 2. Estructura del Proyecto y Mapa de Código

El proyecto ha sido organizado siguiendo un patrón de separación de responsabilidades (Separation of Concerns), dividiendo cada capa de la arquitectura en su propio módulo independiente para facilitar el mantenimiento y la escalabilidad.

### 2.1. Árbol de Directorios

El repositorio principal (`202010367_LAB_P1_SO1_VacJun2026-develop`) se estructura de la siguiente manera:

Plaintext

```
202010367_LAB_P1_SO1_VacJun2026-develop/
├── bash_scripts/     # Scripts de automatización de carga (generador.sh)
├── go_daemon/        # Orquestador central en Go (main.go, go.mod, go.sum)
├── grafana_setup/    # Infraestructura de visualización (docker-compose.yml)
└── kernel_module/    # Lógica de extracción de bajo nivel en C (modulo.c, Makefile)
```

### 2.2. Mapa de Funciones Principales (Orquestador en Go)

El archivo `main.go` concentra la lógica de control del sistema. En lugar de desarrollar un script monolítico, las responsabilidades se han delegado en las siguientes funciones clave:
<img width="1104" height="690" alt="capturaTecnico1" src="https://github.com/user-attachments/assets/f3d928ce-17b6-4a5b-a02e-2acf68182aec" />

- **`startInfrastructure()`**: Automatiza el despliegue de las bases de datos y el panel de control invocando a Docker Compose en segundo plano.
- **`setupCronjob()` y `cleanupCronjob()`**: Administran la inyección y remoción segura del script generador de estrés dentro del planificador de tareas (`crontab`) nativo de Linux.
- **`loadKernelModule()`**: Solicita privilegios al sistema para montar el archivo compilado `.ko` dentro del kernel del host.
- **`gestionarContenedores(tel Telemetry, rdb *redis.Client)`**: Representa el núcleo de las reglas de negocio. Recibe la telemetría en tiempo real, cruza los identificadores de Docker con las métricas de Kernel, ordena el arreglo de mayor a menor consumo y ejecuta las acciones de mitigación (`docker rm -f`) respetando los umbrales mínimos.
- **`main()`**: Inicializa el canal de escucha de señales del sistema operativo (para un apagado seguro), establece la conexión directa con Valkey y mantiene vivo el ciclo iterativo principal que se ejecuta cada 20 segundos.

<img width="1204" height="685" alt="capturaTecnico2" src="https://github.com/user-attachments/assets/db8551e3-38fa-4e14-8d61-08bb1849ed2a" />

### 2.3. Módulo de Telemetría (C - modulo.c)

**Módulo de Telemetría (C - `modulo.c`)**
Este archivo contiene el código de bajo nivel inyectado en el Kernel. Sus funciones primordiales son:

- **`get_process_cmdline(struct task_struct *task)`**: Accede de forma segura a la memoria virtual de un proceso iterado para extraer la línea de comandos exacta con la que fue ejecutado, gestionando los bloqueos (`down_read`) para evitar colisiones.
- **`sysinfo_show(struct seq_file *m, void *v)`**: Es la función central de recolección. Extrae la RAM total/libre mediante `si_meminfo`, recorre la lista de procesos con `for_each_process` calculando uso de CPU y memoria (VSZ/RSS), y concatena todos estos valores estructurándolos nativamente en formato JSON.
- **`sysinfo_init()` y `sysinfo_exit()`**: Registran y eliminan, respectivamente, el archivo virtual dentro de `/proc/continfo_pr1_so1_202010367`, enlazándolo a las operaciones de lectura del sistema operativo.
<img width="1204" height="685" alt="capturaTecnico3" src="https://github.com/user-attachments/assets/90d4b047-af22-453c-b9e0-ff8dafc1ce3d" />


### 2.3. Generador de Carga (Bash - [generador.sh](http://generador.sh/))

**Generador de Carga (Bash - `generador.sh`)**
Es el motor de estrés del sistema. Consiste en un ciclo `for` que itera 5 veces. En cada iteración, utiliza la variable `$RANDOM` del sistema para seleccionar y ejecutar dinámicamente (`eval`) uno de los 3 comandos de Docker exigidos por el proyecto (Contenedores en C, comandos de cálculo matemático `bc` o durmientes `sleep`).

### 3. Requisitos Previos y Entorno

Para garantizar la correcta compilación y ejecución de todos los módulos del proyecto, el entorno de despliegue (máquina virtual o servidor físico) debe contar con una distribución basada en Linux y las siguientes herramientas instaladas.

A continuación, se detalla el paso a paso para la instalación de las dependencias necesarias:

**Paso 1: Actualizar los repositorios del sistema**
Antes de instalar cualquier paquete, es vital sincronizar los repositorios del sistema operativo:


```bash
sudo apt update && sudo apt upgrade -y
```

**Paso 2: Instalación de Compiladores y Cabeceras del Kernel**
Para compilar el módulo escrito en C, se requieren las herramientas de desarrollo esenciales (`build-essential` y `make`) junto con las cabeceras (`linux-headers`) que coincidan exactamente con la versión del kernel en ejecución:


```bash
sudo apt install build-essential make -y
sudo apt install linux-headers-$(uname -r) -y
```

**Paso 3: Instalación del motor de Contenedores (Docker & Docker Compose)**
El proyecto requiere Docker para aislar las cargas de prueba, Grafana y Valkey.


```bash
# Instalar Docker Engine
sudo apt install docker.io -y

# Habilitar el servicio para que inicie con el sistema
sudo systemctl enable --now docker

# Agregar el usuario actual al grupo de Docker (requiere reiniciar sesión o terminal)
sudo usermod -aG docker $USER

# Instalar Docker Compose (V2)
sudo apt install docker-compose-v2 -y
```

**Paso 4: Instalación del compilador de Go**
El orquestador central está desarrollado en Go. Debido a las dependencias de los módulos (como el cliente de Redis/Valkey), se requiere la versión 1.24 o superior. La forma más estable de instalar la versión reciente en Ubuntu es mediante el gestor de paquetes `snap`:

```bash
sudo snap install go --classic
```

*Nota para el despliegue:* Una vez que todos los requisitos estén instalados, el proyecto puede ser levantado en su totalidad mediante la compilación del módulo (`make` y `sudo insmod`) y la ejecución del orquestador (`go run main.go`), el cual se encargará automáticamente de levantar la infraestructura de bases de datos y configurar las tareas programadas.

## 4. Instrucciones de Clonación y Despliegue (Paso a Paso)

Para poner en marcha la arquitectura completa del Gestor de Contenedores, siga estrictamente el siguiente flujo de trabajo en la terminal del sistema anfitrión:

**Paso 1: Clonar el Repositorio**
Descargue el código fuente del proyecto desde el repositorio oficial e ingrese al directorio de trabajo:

```bash
git clone https://github.com/MarceJua/202010367_LAB_P1_SO1_VacJun2026.git
cd 202010367_LAB_P1_SO1_VacJun2026-develop
```

**Paso 2: Compilación e Inyección del Módulo de Kernel (C)**
Navegue al directorio del módulo de Kernel, recompile el código fuente para generar el objeto de kernel (`.ko`) y móntelo en el sistema utilizando privilegios de superusuario:

```bash
cd kernel_module
make clean
make
sudo insmod modulo.ko
```

*(Puede verificar que el módulo está extrayendo la telemetría ejecutando `cat /proc/continfo_pr1_so1_202010367`)*.

**Paso 3: Instalación de Dependencias de Go**
El orquestador central utiliza librerías de terceros (como el driver de Redis/Valkey) que deben ser descargadas. Navegue a la carpeta del Daemon y sincronice los módulos de Go:

```bash
cd ../go_daemon
go mod tidy
```

**Paso 4: Ejecución del Orquestador y Levantamiento Automático**
Inicie el servicio del Daemon en Go. Este proceso está programado para ser autónomo; al iniciar, se encargará de levantar automáticamente la infraestructura web (`docker-compose up -d`) y de inyectar el programador de tareas en el sistema operativo:

```go
go run main.go
```

*(Mantenga esta terminal abierta para observar los registros de eliminación y ordenamiento en tiempo real).*

**Paso 5: Configuración de Visualización (Grafana)**

1. Abra un navegador web y acceda a `http://localhost:3000`.
2. Inicie sesión (Usuario por defecto: `admin` / `admin`).
3. Agregue una nueva conexión de origen de datos (**Data Source**) tipo **Redis**.
4. En el campo *Address*, configure la URI como `valkey:6379` y guarde la conexión.
5. Proceda a importar o construir los paneles de visualización según las llaves exportadas por el Daemon (`telemetria:actual`, `telemetria:top5_ram`, etc.).

## 5. Lógica Central y Algoritmos

El núcleo de este proyecto no se basa en soluciones pre-empaquetadas, sino en el desarrollo desde cero de algoritmos de extracción, cruce de información y toma de decisiones a nivel de sistema operativo y espacio de usuario.

### 5.1. Extracción de Métricas (Módulo de Kernel)

La obtención de la telemetría se realiza directamente interactuando con las estructuras internas del Kernel de Linux mediante el lenguaje C. El módulo `modulo.c` utiliza la macro `for_each_process(task)` para iterar a través de la lista doblemente enlazada de todos los procesos activos representados por la estructura `task_struct`.

Para obtener el consumo de recursos de cada proceso, el algoritmo accede al descriptor de memoria `mm_struct` (`task->mm`):

- **VSZ (Virtual Memory Size):** Se calcula leyendo `task->mm->total_vm` y realizando un corrimiento de bits (`<< (PAGE_SHIFT - 10)`) para convertir la memoria de páginas a Kilobytes.
- **RSS (Resident Set Size):** Se obtiene mediante la función `get_mm_rss(task->mm)` para cuantificar la memoria física real asignada al proceso.
- **Uso de CPU:** Se calcula sumando el tiempo de ejecución en modo usuario (`utime`) y modo kernel (`stime`), dividiéndolo entre los "jiffies" totales transcurridos y el número de núcleos disponibles.

Toda esta información es concatenada mediante `seq_printf` dándole una estructura formal de JSON y exponiéndola como un nodo de solo lectura en el sistema de archivos virtual bajo la ruta `/proc/continfo_pr1_so1_202010367`.

<img width="1226" height="783" alt="capturaTecnico4" src="https://github.com/user-attachments/assets/8457cbe6-88a1-4bb4-9638-5e1b88ab468a" />


### 5.2. Ciclo de Vida y Gestión de Contenedores (Go Daemon)

El servicio orquestador, desarrollado en Go (`main.go`), opera mediante una subrutina principal que se despierta cada 20 segundos para evaluar la salud del sistema. Su algoritmo se divide en cuatro fases críticas:

1. **Mapeo y Clasificación:** Se extrae una lista de los contenedores Docker en ejecución a través del comando `docker ps --format`, omitiendo expresamente a los servicios de infraestructura interna (`grafana` y `valkey`). En este paso, el algoritmo clasifica el tipo de carga analizando la imagen y el comando del contenedor ("Alto" para `go-client` o comandos matemáticos pesados `bc`, y "Bajo" para las imágenes `alpine` durmientes).
2. **Cruce de Datos (Relación Docker-Kernel):** Dado que Docker abstrae los identificadores, el Daemon ejecuta un `docker inspect` para recuperar el "PID State" nativo del contenedor en el host de Linux. Este PID se busca dentro del JSON deserializado del Módulo de Kernel, asociando las métricas físicas de hardware al identificador virtual del contenedor.
3. **Ordenamiento de Prioridad:** El arreglo de contenedores se somete a un algoritmo de ordenamiento estricto (`sort.Slice`) basándose en reglas de negocio en cascada. Se prioriza descendentemente el mayor consumidor de `RAM (%)`. Si existe un empate, se evalúa el `VSZ`, seguido del `RSS`, y como criterio final de desempate, el `Uso de CPU`.
4. **Ejecución Segura:** Antes de realizar cualquier acción destructiva, se valida el umbral de supervivencia (mínimo 2 contenedores Altos y 3 Bajos). Si las reglas se cumplen, se ejecuta un subproceso con el comando `docker rm -f` para eliminar al mayor infractor en la posición inicial del arreglo ordenado, estabilizando así los recursos de la máquina virtual.

### 5.3. Manejo de Señales y Limpieza Segura (Graceful Shutdown)

Una arquitectura robusta no solo debe saber iniciar correctamente, sino también finalizar de forma segura para no corromper el entorno. El Daemon implementa un canal (`make(chan os.Signal)`) registrado mediante la librería `os/signal` para interceptar interrupciones del sistema operativo (`syscall.SIGTERM` o pulsaciones `Ctrl+C`).

Al capturar la señal de apagado, el orquestador aborta la lectura de telemetría y desencadena la función `cleanupCronjob()`. Esta rutina filtra el archivo `crontab` en memoria mediante comandos nativos de Bash (`grep -v "generador.sh"`), eliminando la tarea programada que generaba el estrés de los contenedores antes de devolver el control de la terminal. Esto previene que la máquina virtual experimente sobrecargas fantasmas o fugas de memoria en segundo plano cuando el Daemon ya no está operativo.

<img width="1210" height="381" alt="capturaTecnico5" src="https://github.com/user-attachments/assets/995708ee-f1c6-40b3-a381-db5a55fc806a" />


## 6. Persistencia y Visualización de Datos

A nivel arquitectónico, se tomó la decisión técnica de trasladar el procesamiento de datos complejos desde el "frontend" de visualización hacia el "backend" del orquestador.

En lugar de que Grafana intente parsear y ordenar arreglos masivos de JSON para graficar, el Daemon en Go realiza un pre-procesamiento de la telemetría en cada iteración de su ciclo principal. El algoritmo de Go clona la lista completa de procesos capturados por el Kernel y realiza dos ordenamientos globales (uno enfocado puramente en el uso de RAM y otro en el de CPU) para extraer a los 5 mayores consumidores (El "Top 5").

Tanto la foto actual del sistema (`telemetria:actual`), como los mapas pre-calculados del Top 5 (`telemetria:top5_ram`, `telemetria:top5_cpu`) y el acumulador histórico de eliminaciones (`telemetria:eliminados`) se serializan y se inyectan en una base de datos Valkey mediante su cliente de Go-Redis.

Grafana, actuando como un consumidor ligero mediante el origen de datos *Redis Datasource*, simplemente consulta estas llaves pre-digeridas aplicando transformaciones de tipo `Extract Fields -> JSON`. Esto permite un renderizado en tiempo real altamente optimizado sin penalizar el rendimiento del servidor. El resultado es un panel interactivo que monitorea métricas críticas y refleja de forma inmediata las acciones defensivas ejecutadas por el Daemon.

<img width="1193" height="633" alt="capturaTecnico6" src="https://github.com/user-attachments/assets/222b6327-703d-4c24-acc0-c0f014d404fa" />

<img width="1193" height="633" alt="capturaTecnico7" src="https://github.com/user-attachments/assets/65039137-758d-4e12-beae-f6727aac8e61" />


