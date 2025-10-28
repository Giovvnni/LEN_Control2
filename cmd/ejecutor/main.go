package main

import (
	"context"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"control2/internal/ejecucion"
	"control2/internal/trabajo"
)

// FilaMedicion describe el formato mínimo de una fila de salida.
// Se documenta aquí para facilitar la lectura del CSV generado.
type FilaMedicion struct {
	Modo        string // "especulativa" o "secuencial"
	Ejecucion   int
	RamaGanadora string
	TiempoMs    int64
}

// función auxiliar para crear el archivo CSV
// crearArchivoCSV crea y prepara el writer CSV con el encabezado esperado.
// Devuelve el writer y el fichero abierto para que el llamador lo cierre.
func crearArchivoCSV(nombre string) (*csv.Writer, *os.File, error) {
	archivo, err := os.Create(nombre)
	if err != nil {
		return nil, nil, err
	}

	writer := csv.NewWriter(archivo)
	// Añadimos columnas para traza, promedio y errores para facilitar el análisis
	if err := writer.Write([]string{"modo", "ejecucion", "rama_ganadora", "tiempo_ms", "traza", "promedio_traza", "error_ganadora", "error_perdedora"}); err != nil {
		return nil, nil, err
	}
	writer.Flush()
	return writer, archivo, nil
}

func main() {
	// ----- parámetros por línea de comandos -----
	n := flag.Int("n", 400, "tamaño de las matrices para la decisión")
	umbral := flag.Int("umbral", 10000, "valor usado para decidir la rama ganadora (comparación absoluta)")
	umbralMedia := flag.Float64("umbral_media", 0.0, "si >0 se usa como umbral sobre la traza normalizada (promedio por término)")
	salida := flag.String("archivo", "resultados.csv", "nombre del archivo CSV de salida")
	dificultad := flag.Int("dificultad", 5, "dificultad para la prueba de trabajo")
	limitePrimos := flag.Int("primos", 500000, "límite superior para buscar primos")
	repeticiones := flag.Int("repeticiones", 30, "número de ejecuciones para promediar")
	flag.Parse()

	writer, archivo, err := crearArchivoCSV(*salida)
	if err != nil {
		log.Fatalf("no se pudo crear archivo CSV: %v", err)
	}
	defer func() {
		writer.Flush()
		archivo.Close()
	}()

	// Imprimir configuración efectiva para trazabilidad de la ejecución.
	fmt.Printf("Configuración: n=%d umbral=%d umbral_media=%f dificultad=%d primos=%d repeticiones=%d salida=%s\n",
		*n, *umbral, *umbralMedia, *dificultad, *limitePrimos, *repeticiones, *salida)

	// Se define la función de decisión por iteración. Esta función calcula la
	// traza (o su promedio) y devuelve la rama prevista: "A" o "B".

	// Definición de las dos ramas que se ejecutarán especulativamente.
	// Cada rama acepta un context para permitir cancelación cooperativa.
	ramaA := func(ctx context.Context) (any, error) {
		hash, nonce, err := trabajo.SimularPruebaDeTrabajo(ctx, "bloque_demo", *dificultad)
		if err != nil {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			return fmt.Sprintf("nonce=%d hash=%s", nonce, hash), nil
		}
	}

	ramaB := func(ctx context.Context) (any, error) {
		primos, err := trabajo.BuscarPrimos(ctx, *limitePrimos)
		if err != nil {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			return len(primos), nil
		}
	}
	// ----- ejecuciones especulativas -----
	// En cada iteración se lanzan ambas ramas en paralelo mediante
	// ejecucion.Especulativa, se evalúa la decisión y se cancela la rama
	// perdedora a través del contexto.
	for i := 1; i <= *repeticiones; i++ {
		// variables por-iteración para capturar detalles de la decisión
		var trazaVal int
		var promedioVal float64

		// La función de decisión calcula la traza y, según la flag
		// `-umbral_media` o `-umbral`, selecciona la rama "A" o "B".
		funcionDecision := func() string {
			trazaVal = trabajo.CalcularTrazaProductoMatrices(*n)
			promedioVal = float64(trazaVal) / float64((*n)*(*n))
			if *umbralMedia > 0 {
				if promedioVal >= *umbralMedia {
					return "A"
				}
				return "B"
			}
			if trazaVal >= *umbral {
				return "A"
			}
			return "B"
		}

		ctx, cancelar := context.WithCancel(context.Background())
		inicio := time.Now()
		ganadora, perdedora := ejecucion.Especulativa(ctx, ramaA, ramaB, funcionDecision)
		cancelar()
		duracion := time.Since(inicio)

		// Preparar campos de error para registrar en el CSV.
		errGan := ""
		errPer := ""
		if ganadora.Error != nil {
			errGan = ganadora.Error.Error()
		}
		if perdedora.Error != nil {
			errPer = perdedora.Error.Error()
		}

		// registrar traza, promedio y errores en el CSV
		writer.Write([]string{
			"especulativa",
			strconv.Itoa(i),
			ganadora.Rama,
			strconv.FormatInt(duracion.Milliseconds(), 10),
			strconv.Itoa(trazaVal),
			fmt.Sprintf("%f", promedioVal),
			errGan,
			errPer,
		})
		writer.Flush()

		// Registrar y notificar si la rama perdedora fue cancelada.
		if perdedora.Error != nil && errors.Is(perdedora.Error, context.Canceled) {
			fmt.Println("Rama perdedora cancelada (especulativa):", perdedora.Rama)
		}

		fmt.Println("Ejecución especulativa", i, "->", ganadora.Rama, "duró", duracion, "promedio=", promedioVal)
	}

	// ----- ejecuciones secuenciales -----
	// En modo secuencial primero se decide y luego se ejecuta solo la rama
	// elegida; por tanto no es necesaria la cancelación cooperativa aquí.
	ejecutarA := func() (any, error) {
		// usar Background context para la ejecución secuencial (no cancelable aquí)
		hash, nonce, err := trabajo.SimularPruebaDeTrabajo(context.Background(), "bloque_demo", *dificultad)
		if err != nil {
			return nil, err
		}
		return fmt.Sprintf("nonce=%d hash=%s", nonce, hash), nil
	}
	ejecutarB := func() (any, error) {
		primos, err := trabajo.BuscarPrimos(context.Background(), *limitePrimos)
		if err != nil {
			return nil, err
		}
		return len(primos), nil
	}

	for i := 1; i <= *repeticiones; i++ {
		var trazaVal int
		var promedioVal float64

		funcionDecisionSeq := func() string {
			trazaVal = trabajo.CalcularTrazaProductoMatrices(*n)
			promedioVal = float64(trazaVal) / float64((*n)*(*n))
			if *umbralMedia > 0 {
				if promedioVal >= *umbralMedia {
					return "A"
				}
				return "B"
			}
			if trazaVal >= *umbral {
				return "A"
			}
			return "B"
		}

		inicio := time.Now()
		res := ejecucion.Secuencial(funcionDecisionSeq, ejecutarA, ejecutarB)
		duracion := time.Since(inicio)

		errGan := ""
		if res.Error != nil {
			errGan = res.Error.Error()
		}

		writer.Write([]string{
			"secuencial",
			strconv.Itoa(i),
			res.Rama,
			strconv.FormatInt(duracion.Milliseconds(), 10),
			strconv.Itoa(trazaVal),
			fmt.Sprintf("%f", promedioVal),
			errGan,
			"",
		})
		writer.Flush()

		if res.Error != nil && errors.Is(res.Error, context.Canceled) {
			// En teoría no se espera cancelación en secuencial, pero se registra
			// por completitud si ocurre algún error de contexto.
			fmt.Println("Rama cancelada (secuencial):", res.Rama)
		}

		fmt.Println("Ejecución secuencial", i, "->", res.Rama, "duró", duracion, "promedio=", promedioVal)
	}

	fmt.Println("Todo listo. Resultados guardados en:", *salida)
}
