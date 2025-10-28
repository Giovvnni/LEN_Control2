# Control2 — Ejecutor especulativo
Integrantes:
-Joaquín Aguilera
-Bruno González
-Giovanni Vásquez

Repositorio: (https://github.com/Giovvnni/LEN_Control2)

Resumen
---
Proyecto de ejemplo que compara una ejecución especulativa (dos ramas A y B ejecutadas en paralelo) contra una ejecución secuencial. El programa genera un CSV con mediciones por ejecución y permite analizar el speedup entre ambos modelos.

Cómo compilar
---
Recomendado (desde la raíz del proyecto):

```bash
go mod tidy
go build -o ejecutor ./cmd/ejecutor
```

O usando el Makefile:

```bash
make build
# o para compilar + ejecutar (usa los valores del Makefile):
make
```

Cómo ejecutar
---
Ejemplo para ejecutar el experimento (usa los valores por defecto si no se le dan parametros):

```bash
./ejecutor -n 400 -umbral 10000 -archivo resultados.csv -dificultad 5 -primos 500000 -repeticiones 30
```

La opción `-umbral_media` permite comparar la traza normalizada (traza / n^2) en lugar de la traza absoluta. Por ejemplo:

```bash
./ejecutor -n 400 -umbral_media 21.0 -repeticiones 10
```

Después de ejecutar obtendrás `resultados.csv` (o el nombre que se indique con `-archivo`). También hay un comando de análisis en `cmd/analisis/main.go` que procesa el CSV.

Cómo generar el análisis:
---

```bash
go run ./cmd/analisis/main.go resultados.csv
```

Reporte simple
---
La tabla siguiente muestra los tiempos promedio (en ms) por modo calculados a partir de `resultados.csv` en este repositorio y el Speedup calculado como:

$$Speedup = \frac{T_{secuencial}}{T_{especulativo}}$$

Valores calculados desde `resultados.csv` (ejecución usada como referencia: 	 
-n 3000 
-umbral_media 20.25 
-archivo resultados.csv 
-dificultad 6 
-primos 5000000 
-repeticiones 30
):

| Modo        | Promedio tiempo (ms) |
|-------------|----------------------:|
| Especulativo| 438.03               |
| Secuencial  | 609.80               |

Speedup = 609.80 / 438.03 ≈ 1.39

Interpretación: en este experimento de referencia la ejecución especulativa presenta un speedup ≈ 1.39 frente a la secuencial, es decir, la versión especulativa fue aproximadamente un 39% más rápida en promedio. Esto indica que, con los parámetros usados, la superposición de la evaluación de la condición y la ejecución de las ramas (y la cancelación cooperativa de la perdedora) produce una mejora significativa del rendimiento en estas mediciones.

