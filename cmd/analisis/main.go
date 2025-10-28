package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

// Medicion representa una fila útil del CSV de resultados.
// Se mantiene la estructura mínima necesaria para el análisis.
type Medicion struct {
	Modo        string
	Ejecucion   int
	Rama        string
	TiempoMs    int64
}

func main() {
	// El programa espera un CSV como argumento y produce promedios y speedup.
	if len(os.Args) < 2 {
		fmt.Println("Uso: go run cmd/analisis/main.go <archivo.csv>")
		return
	}

	nombreArchivo := os.Args[1]
	archivo, err := os.Open(nombreArchivo)
	if err != nil {
		fmt.Println("Error al abrir el archivo:", err)
		return
	}
	defer archivo.Close()

	// Leer todo el CSV en memoria (suficiente para ficheros de tamaño razonable)
	lector := csv.NewReader(archivo)
	lineas, err := lector.ReadAll()
	if err != nil {
		fmt.Println("Error al leer el archivo CSV:", err)
		return
	}

	var totalEspeculativa, totalSecuencial int64
	var cantidadEspeculativa, cantidadSecuencial int64

	// Se asume que la primera fila es encabezado; se procesan las siguientes.
	for i := 1; i < len(lineas); i++ {
		fila := lineas[i]
		if len(fila) < 4 {
			// fila malformada: se ignora
			continue
		}
		modo := fila[0]
		tiempo, _ := strconv.ParseInt(fila[3], 10, 64)

		if modo == "especulativa" {
			totalEspeculativa += tiempo
			cantidadEspeculativa++
		} else if modo == "secuencial" {
			totalSecuencial += tiempo
			cantidadSecuencial++
		}
	}

	// Comprobar que hay datos de ambos modos antes de calcular
	if cantidadEspeculativa == 0 || cantidadSecuencial == 0 {
		fmt.Println("Faltan datos en el CSV. Asegúrese de ejecutar ambas versiones.")
		return
	}

	// Cálculo de medias y speedup (se imprime en consola)
	promedioEspeculativa := float64(totalEspeculativa) / float64(cantidadEspeculativa)
	promedioSecuencial := float64(totalSecuencial) / float64(cantidadSecuencial)
	speedup := promedioSecuencial / promedioEspeculativa

	fmt.Println("---- Resultados del análisis ----")
	fmt.Printf("Promedio especulativa: %.2f ms\n", promedioEspeculativa)
	fmt.Printf("Promedio secuencial : %.2f ms\n", promedioSecuencial)
	fmt.Printf("Speedup obtenido    : %.2f\n", speedup)
	fmt.Println("--------------------------------")
}
