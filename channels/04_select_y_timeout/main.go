// Package main indica que este archivo genera un programa ejecutable.
package main

import (
	// fmt permite mostrar resultados en la consola.
	"fmt"
	// time permite simular duraciones y crear el temporizador del timeout.
	"time"
)

// cocinar simula un chef que tarda cierto tiempo en preparar un plato.
// chef y plato identifican el trabajo, duracion determina cuánto tarda y
// salida es el channel de solo envío donde se entrega el resultado.
func cocinar(chef, plato string, duracion time.Duration, salida chan<- string) {
	// Sleep suspende únicamente esta goroutine, no todo el programa.
	time.Sleep(duracion)

	// Cuando termina la espera, enviamos el resultado al channel correspondiente.
	salida <- chef + " terminó: " + plato
}

// main inicia dos trabajos y utiliza select para esperar sus resultados.
func main() {
	// Cada channel tiene capacidad para un resultado.
	// El búfer permite que una goroutine entregue su resultado incluso si main
	// acaba de atender otro caso del select.
	resultadoAna := make(chan string, 1)
	resultadoLuis := make(chan string, 1)

	// Ana terminará antes del límite de un segundo.
	go cocinar("Ana", "Ajiaco", 200*time.Millisecond, resultadoAna)

	// Luis tardará más que el límite; esto permite demostrar el timeout.
	go cocinar("Luis", "Sancocho", 2*time.Second, resultadoLuis)

	// El temporizador establece un límite total de un segundo.
	// NewTimer es útil cuando necesitamos detener o reutilizar el temporizador.
	limite := time.NewTimer(1 * time.Second)
	// Stop libera los recursos del temporizador si main termina antes.
	defer limite.Stop()

	// Esperamos inicialmente los dos resultados.
	pendientes := 2

	// El ciclo continúa mientras falte por lo menos un chef.
	for pendientes > 0 {
		// select espera hasta que uno de sus casos pueda continuar.
		// Si varios están listos, Go elige uno de ellos.
		select {
		case mensaje := <-resultadoAna:
			// Este caso se ejecuta cuando el channel de Ana tiene un valor.
			fmt.Println(mensaje)
			// Ya esperamos un resultado menos.
			pendientes--

		case mensaje := <-resultadoLuis:
			// Este caso se ejecutaría si Luis terminara antes del timeout.
			fmt.Println(mensaje)
			pendientes--

		case <-limite.C:
			// Este caso evita esperar indefinidamente por un chef lento.
			fmt.Println("Tiempo agotado: todavía quedan platos pendientes")
			// return termina main y, por lo tanto, termina el programa.
			return
		}
	}

	// Solo se imprime si pendientes llegó a cero antes del timeout.
	fmt.Println("Todos los chefs terminaron a tiempo")
}
