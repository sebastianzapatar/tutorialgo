// Package main indica que este archivo genera un programa ejecutable.
package main

import (
	// fmt permite mostrar en consola qué goroutine está trabajando.
	"fmt"
	// runtime permite consultar información del motor de ejecución de Go.
	"runtime"
	// time permite simular duraciones distintas para cada tarea.
	"time"
)

// preparar simula el trabajo de un cocinero sobre un plato.
// id ayuda a identificar en la salida cuál goroutine escribió cada línea.
func preparar(id int, plato string) {
	// Cada goroutine duerme un tiempo diferente.
	// El operador % obtiene el residuo, así las duraciones se alternan.
	duracion := time.Duration(id%3+1) * 100 * time.Millisecond

	// Sleep suspende ÚNICAMENTE esta goroutine.
	// Las demás goroutines siguen avanzando mientras tanto.
	time.Sleep(duracion)

	// El orden en que aparezcan estas líneas cambia entre ejecuciones.
	fmt.Printf("Cocinero %d terminó %s (tardó %v)\n", id, plato, duracion)
}

// main lanza varias goroutines dentro de un ciclo.
func main() {
	// NumCPU indica cuántos núcleos tiene la máquina.
	// Go puede repartir las goroutines entre todos ellos.
	fmt.Println("Núcleos disponibles:", runtime.NumCPU())

	// NumGoroutine cuenta las goroutines vivas en este momento.
	// Antes de lanzar nada solo existe una: main.
	fmt.Println("Goroutines antes del ciclo:", runtime.NumGoroutine())

	// Slice con los platos que se van a preparar.
	platos := []string{"Ajiaco", "Bandeja paisa", "Sancocho", "Trucha"}

	// range entrega el índice y el valor de cada elemento del slice.
	for indice, plato := range platos {
		// Cada iteración crea una goroutine NUEVA e independiente.
		//
		// Desde Go 1.22 las variables indice y plato son nuevas en cada
		// iteración, por eso pasarlas aquí es seguro. En versiones anteriores
		// todas las goroutines compartían la misma variable y solían imprimir
		// el último valor del ciclo; por eso todavía se recomienda pasar los
		// datos como argumentos: deja la intención explícita.
		go preparar(indice+1, plato)
	}

	// Justo después del ciclo ya existen main + 4 goroutines.
	fmt.Println("Goroutines después del ciclo:", runtime.NumGoroutine())

	// Otra vez usamos Sleep como parche temporal para no terminar main.
	// En el ejemplo 03 lo reemplazamos por sync.WaitGroup.
	time.Sleep(1 * time.Second)

	// Al final del programa las goroutines ya terminaron y solo queda main.
	fmt.Println("Goroutines al final:", runtime.NumGoroutine())

	// Idea principal:
	// una goroutine cuesta unos pocos kilobytes de pila, por eso crear miles
	// es normal en Go. Lo que NO es normal es asumir un orden de ejecución:
	// el planificador decide, y ese orden puede cambiar en cada corrida.
}
