// Package main indica que este archivo genera un programa ejecutable.
package main

import (
	// fmt permite mostrar los resultados de las dos estrategias.
	"fmt"
	// sync aporta WaitGroup para esperar a las goroutines.
	"sync"
	// time permite simular el tiempo de preparación.
	"time"
)

// Plato es el resultado que produce cada goroutine.
type Plato struct {
	// Nombre identifica la preparación.
	Nombre string
	// Calorias es el dato calculado por la goroutine.
	Calorias int
}

// cocinar simula el cálculo que hace cada goroutine.
func cocinar(nombre string) Plato {
	// Cada plato tarda distinto: así se nota la diferencia entre las dos
	// estrategias que compara este ejemplo.
	time.Sleep(time.Duration(len(nombre)) * 40 * time.Millisecond)

	// len cuenta los caracteres del nombre; sirve como cálculo de ejemplo.
	return Plato{Nombre: nombre, Calorias: len(nombre) * 50}
}

// conWaitGroup recoge los resultados en un slice compartido.
//
// Funciona bien cuando se sabe de antemano cuántos resultados habrá
// y en qué posición va cada uno.
func conWaitGroup(nombres []string) []Plato {
	// Reservamos una posición por cada nombre de entrada.
	platos := make([]Plato, len(nombres))

	var wg sync.WaitGroup

	for i, nombre := range nombres {
		wg.Add(1)

		go func(i int, nombre string) {
			defer wg.Done()

			// Cada goroutine escribe en su propio índice: no hay conflicto.
			platos[i] = cocinar(nombre)
		}(i, nombre)
	}

	// Wait garantiza que el slice esté completo antes de devolverlo.
	wg.Wait()

	// Limitación: main no ve NADA hasta que la última goroutine termina.
	return platos
}

// conChannel entrega cada resultado apenas está listo.
//
// Devuelve un channel de solo lectura (<-chan Plato) para que quien lo
// reciba pueda consumir valores pero no enviarlos por error.
func conChannel(nombres []string) <-chan Plato {
	// El channel es el conducto por donde viajarán los resultados.
	resultados := make(chan Plato)

	var wg sync.WaitGroup

	for _, nombre := range nombres {
		wg.Add(1)

		go func(nombre string) {
			defer wg.Done()

			// En lugar de escribir en un slice, la goroutine ENVÍA su
			// resultado. El envío entrega el dato y sincroniza a la vez.
			resultados <- cocinar(nombre)
		}(nombre)
	}

	// Esta goroutine coordinadora es el patrón clásico de Go:
	// espera a todos los productores y solo entonces cierra el channel.
	//
	// No se puede cerrar antes (las goroutines fallarían al enviar sobre un
	// channel cerrado) ni llamar a wg.Wait() directamente en esta función:
	// eso bloquearía antes de devolver el channel y nadie podría recibir.
	go func() {
		wg.Wait()
		close(resultados)
	}()

	// Retornamos de inmediato; el trabajo continúa en segundo plano.
	return resultados
}

// main compara las dos formas de recoger resultados.
func main() {
	nombres := []string{"Sancocho", "Arepa", "Ajiaco"}

	// --- Estrategia 1: WaitGroup + slice ---
	fmt.Println("--- Con WaitGroup: todo llega al final ---")
	inicio := time.Now()
	for _, plato := range conWaitGroup(nombres) {
		// Estas líneas aparecen todas juntas, después de la última goroutine.
		fmt.Printf("%s: %d calorías (a los %v)\n",
			plato.Nombre, plato.Calorias, time.Since(inicio).Round(10*time.Millisecond))
	}

	// --- Estrategia 2: WaitGroup + channel ---
	fmt.Println("\n--- Con channel: cada resultado llega apenas está listo ---")
	inicio = time.Now()
	// range sobre un channel recibe valores hasta que sea cerrado y quede vacío.
	for plato := range conChannel(nombres) {
		fmt.Printf("%s: %d calorías (a los %v)\n",
			plato.Nombre, plato.Calorias, time.Since(inicio).Round(10*time.Millisecond))
	}

	// Conclusión que conecta con la siguiente sección:
	//
	//   WaitGroup responde: ¿ya terminaron todas?
	//   Channel responde:   ¿qué produjo cada una y cuándo?
	//
	// Los dos se usan juntos todo el tiempo. Continúa con la carpeta
	// channels/ para ver búfer, close, select, worker pools y cancelación.
	fmt.Println("\nWaitGroup coordina el tiempo; el channel transporta los datos.")
}
