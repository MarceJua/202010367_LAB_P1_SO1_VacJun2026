#!/bin/bash

# Array con los 3 comandos exigidos por el proyecto
comandos=(
  "docker run -d roldyoran/go-client"
  "docker run -d alpine sh -c 'while true; do echo 2^20 | bc > /dev/null; sleep 2; done'"
  "docker run -d alpine sleep 240"
)

echo "Iniciando despliegue de 5 contenedores aleatorios..."

# Bucle para crear 5 contenedores
for i in {1..5}; do
  # Seleccionar un índice aleatorio entre 0 y 2
  indice=$((RANDOM % 3))

  echo "Creando contenedor $i de 5 (Comando seleccionado: $((indice + 1)) de 3)..."

  # Ejecutar el comando seleccionado
  eval "${comandos[$indice]}"
done

echo "Despliegue finalizado."
