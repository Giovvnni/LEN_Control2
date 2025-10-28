package ejecucion

import (
	"context"
	"time"
)

// Resultado guarda la información del trabajo realizado por una rama
type Resultado struct {
	Rama       string        // "A" o "B"
	Exito      bool          // indica si terminó sin error
	Valor      any           // valor retornado por la función
	Inicio     time.Time     // momento de inicio
	Fin        time.Time     // momento de término
	Duracion   time.Duration // duración total
	Error      error         // error si hubo
}

// TipoFuncion es el tipo de las funciones que se ejecutarán en las ramas
type TipoFuncion func(ctx context.Context) (any, error)

// ejecutarRama lanza una función y mide su tiempo
func ejecutarRama(ctx context.Context, nombreRama string, fn TipoFuncion) Resultado {
	res := Resultado{
		Rama:   nombreRama,
		Inicio: time.Now(),
	}

	valor, err := fn(ctx)

	res.Fin = time.Now()
	res.Duracion = res.Fin.Sub(res.Inicio)
	res.Exito = (err == nil)
	res.Error = err
	res.Valor = valor

	return res
}

// Especulativa ejecuta dos ramas en paralelo y usa una decisión para elegir una
func Especulativa(
	ctx context.Context,
	funcionA TipoFuncion,
	funcionB TipoFuncion,
	decidir func() string, // debe devolver "A" o "B"
) (ganadora Resultado, perdedora Resultado) {

	// Crear contextos separados para poder cancelar cada rama
	ctxA, cancelarA := context.WithCancel(ctx)
	ctxB, cancelarB := context.WithCancel(ctx)

	// Canal para recibir los resultados de las dos goroutines
	canalResultados := make(chan Resultado, 2)

	// Lanzar las dos ramas especulativas
	go func() { canalResultados <- ejecutarRama(ctxA, "A", funcionA) }()
	go func() { canalResultados <- ejecutarRama(ctxB, "B", funcionB) }()

	// Mientras ambas corren, se evalúa la condición costosa
	ramaElegida := decidir() // devuelve "A" o "B"

	// Cancelar la rama perdedora
	if ramaElegida == "A" {
		cancelarB()
	} else {
		cancelarA()
	}

	// Recibir ambos resultados (el orden puede variar)
	var r1, r2 Resultado
	r1 = <-canalResultados
	r2 = <-canalResultados

	// Devolver el resultado de la ganadora y la perdedora
	if r1.Rama == ramaElegida {
		return r1, r2
	}
	return r2, r1
}
