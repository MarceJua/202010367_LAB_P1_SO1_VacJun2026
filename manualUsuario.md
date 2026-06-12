# Manual de Usuario: Panel de Monitoreo de Contenedores

**Universidad de San Carlos de Guatemala (USAC)**

**Facultad de Ingeniería - Sistemas Operativos 1**

**Elaborado por:** Marcelo Andre Juarez Alfaro - 202010367

## 1. ¿Qué es este sistema?

Bienvenido al Sistema Autogestionado de Monitoreo de Contenedores. Esta herramienta fue diseñada para proteger su servidor o máquina virtual contra caídas por falta de memoria. Funciona como un vigilante silencioso: monitorea constantemente la cantidad de recursos (RAM y CPU) que consumen sus programas, y si detecta una sobrecarga provocada por la creación descontrolada de contenedores, elimina automáticamente a los mayores infractores para mantener su sistema estable.

Toda esta actividad se puede visualizar en un Panel de Control interactivo (Dashboard) altamente amigable y en tiempo real.

## 2. Iniciar y Detener el Sistema

El sistema ha sido programado para automatizar la mayor parte de las tareas pesadas. Para que empiece a proteger su equipo, siga estos pasos simples:

**Para iniciar el monitoreo:**

1. Abra la terminal de su sistema Linux.
2. Navegue a la carpeta del programa principal: 

```bash
cd 202010367_LAB_P1_SO1_VacJun2026-develop/go_daemon
```

3. Ejecute el comando de encendido: 

```go
go run main.go
```

*(El sistema le pedirá su contraseña de administrador una vez para iniciar los sensores. Luego de eso, verá mensajes indicando que la lectura fue exitosa. Puede dejar esta ventana minimizada).*

**Para apagar el sistema:**

1. Vaya a la terminal donde dejó el programa corriendo.
2. Presione la combinación de teclas **`Ctrl + C`**.
*(El sistema hará una limpieza automática de las tareas programadas y se detendrá de forma segura).*

<img width="1213" height="594" alt="capturaUsuario1" src="https://github.com/user-attachments/assets/3fa5ac8e-3b03-4ff8-9123-90f45b7bba4c" />


## 3. Guía del Panel de Control (Grafana)

Una vez que el sistema está corriendo, usted puede ver exactamente qué está pasando en su computadora de forma gráfica.

Abra su navegador web de preferencia (como Firefox o Chrome) y visite la dirección: **`http://localhost:3000`**

En su pantalla verá el "Dashboard" principal. A continuación, le explicamos cómo interpretar cada gráfica de su centro de mando:

### A. Indicadores Generales de Salud (Tarjetas Numéricas)

En la parte superior verá tres números grandes. Estos son sus monitores vitales:

- **Total RAM:** Le muestra la cantidad de memoria total instalada en su servidor.
- **Free RAM:** Le indica cuánta memoria tiene completamente libre y sin usar en este preciso momento. Si este número se acerca a cero, su equipo está en peligro.
- **Total Contenedores Eliminados:** Es el registro histórico de cuántos contenedores ha "asesinado" el sistema para proteger su servidor desde que encendió el programa.

<img width="1193" height="633" alt="capturaTecnico6" src="https://github.com/user-attachments/assets/5ae03788-c2d2-4c75-94c7-26e297ba7e91" />


### B. El Historial de Combate (Gráficas de Pastel)

En el centro de su panel, encontrará dos gráficas de pastel circulares (Top 5).
Estas gráficas exponen a los "peores ofensores" de su sistema. Le muestran una lista de los 5 programas que están consumiendo la mayor cantidad de Memoria RAM y Procesador (CPU) respectivamente.

- Si usted nota que un proceso en particular domina más de la mitad de la gráfica, significa que es un programa pesado. Podrá identificar el nombre del programa en la leyenda debajo del círculo.

<img width="1443" height="219" alt="usuario2" src="https://github.com/user-attachments/assets/a73df94f-bebd-4140-8ef6-afaf12e23d8c" />


### C. La Evolución Temporal (Medidores y Líneas)

En la parte inferior de su panel, encontrará los medidores de RAM.

- **RAM Usada:** Muestra el cálculo exacto de la memoria que está siendo ocupada por el sistema.
- *Nota:* Verá cómo este número sube drásticamente cada 2 minutos (cuando ingresan nuevas tareas pesadas al servidor) y cómo vuelve a bajar a los 20 segundos gracias a la acción protectora del Gestor de Contenedores.

<img width="926" height="167" alt="usuario3" src="https://github.com/user-attachments/assets/788a8525-90a7-4b76-a9ec-e03b48b1b6bd" />

<img width="775" height="217" alt="usuario1" src="https://github.com/user-attachments/assets/0c52ff87-6b9e-4f5a-80bf-1bc4c4eeef3c" />



