package ejecucion

import "time"

// TipoDecision define una función que decide si gana la rama A o B
type TipoDecision func() string

// Secuencial ejecuta el proceso de forma tradicional:
// primero decide la rama, y luego ejecuta solo la elegida.
func Secuencial(
	decidir TipoDecision,
	ejecutarA func() (any, error),
	ejecutarB func() (any, error),
) Resultado {

	inicio := time.Now()
	ramaElegida := decidir()

	var valor any
	var err error

	if ramaElegida == "A" {
		valor, err = ejecutarA()
	} else {
		valor, err = ejecutarB()
	}

	fin := time.Now()

	return Resultado{
		Rama:     ramaElegida,
		Exito:    err == nil,
		Valor:    valor,
		Inicio:   inicio,
		Fin:      fin,
		Duracion: fin.Sub(inicio),
		Error:    err,
	}
}
