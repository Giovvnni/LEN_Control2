package trabajo

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"strings"
)

//
// Función 1: Simulación de prueba de trabajo (Proof of Work)
//
// SimularPruebaDeTrabajo busca un nonce cuyo hash tenga un prefijo de ceros
// La función ahora acepta un context.Context y devolverá un error si se cancela.
func SimularPruebaDeTrabajo(ctx context.Context, datosBloque string, dificultad int) (string, int, error) {
	objetivo := strings.Repeat("0", dificultad)
	contador := 0
	for {
		// Revisar cancelación periódicamente
		if contador%1024 == 0 {
			select {
			case <-ctx.Done():
				return "", 0, ctx.Err()
			default:
			}
		}

		texto := fmt.Sprintf("%s%d", datosBloque, contador)
		hashBytes := sha256.Sum256([]byte(texto))
		hashTexto := fmt.Sprintf("%x", hashBytes)

		if strings.HasPrefix(hashTexto, objetivo) {
			return hashTexto, contador, nil
		}
		contador++
	}
}

//
// Función 2: Encontrar números primos hasta un máximo
//
// BuscarPrimos encuentra primos hasta 'hasta'. Acepta un context para poder
// detenerse cooperativamente cuando se solicita cancelación.
func BuscarPrimos(ctx context.Context, hasta int) ([]int, error) {
	var listaPrimos []int

	for i := 2; i < hasta; i++ {
		// comprobar cancelación en cada iteración externa
		if i%512 == 0 {
			select {
			case <-ctx.Done():
				return listaPrimos, ctx.Err()
			default:
			}
		}

		esPrimo := true
		for j := 2; j*j <= i; j++ {
			if i%j == 0 {
				esPrimo = false
				break
			}
		}
		if esPrimo {
			listaPrimos = append(listaPrimos, i)
		}
	}

	return listaPrimos, nil
}

//
// Función 3: Calcular la traza del producto de dos matrices NxN
//
func CalcularTrazaProductoMatrices(n int) int {
	matriz1 := make([][]int, n)
	matriz2 := make([][]int, n)

	for i := 0; i < n; i++ {
		matriz1[i] = make([]int, n)
		matriz2[i] = make([]int, n)
		for j := 0; j < n; j++ {
			matriz1[i][j] = rand.Intn(10)
			matriz2[i][j] = rand.Intn(10)
		}
	}

	traza := 0
	for i := 0; i < n; i++ {
		suma := 0
		for k := 0; k < n; k++ {
			suma += matriz1[i][k] * matriz2[k][i]
		}
		traza += suma
	}

	return traza
}
