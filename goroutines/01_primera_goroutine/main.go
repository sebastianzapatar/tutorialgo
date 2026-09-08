// Package main indica que este archivo genera un programa ejecutable.
package main

import (
	// fmt permite mostrar mensajes en la consola.
	"fmt"
	// time permite pausar la ejecución para observar el comportamiento.
	"time"
)

// saludar es una función normal: no tiene nada especial de concurrencia.
//
// Lo que convierte una función en goroutine NO es cómo se declara,
// sino cómo se llama: con la palabra reservada go delante.
func saludar(nombre string) {
	// Simulamos un trabajo que toma tiempo (una consulta, un cálculo, etc.).
	time.Sleep(100 * time.Millisecond)

	// Esta línea solo se ejecuta después de la espera anterior.
	fmt.Println("Hola,", nombre)
}

// main es el punto donde comienza la ejecución del programa.
//
// Dato clave: main TAMBIÉN es una goroutine (se llama la goroutine principal).
// Cuando la goroutine principal termina, el programa termina de inmediato
// y todas las demás goroutines mueren sin importar si terminaron o no.
func main() {
	// 1) Llamada normal: main se detiene aquí hasta que saludar termina.
	// Esto es ejecución SECUENCIAL.
	fmt.Println("--- Llamada normal (secuencial) ---")
	saludar("Ana")
	fmt.Println("main continuó DESPUÉS de que saludar terminó")

	// 2) Llamada con go: se crea una goroutine nueva.
	// main NO espera; continúa a la siguiente línea inmediatamente.
	fmt.Println("\n--- Llamada con go (concurrente) ---")
	go saludar("Luis")

	// Esta línea se imprime casi siempre ANTES del saludo a Luis,
	// porque saludar todavía está durmiendo sus 100 ms.
	fmt.Println("main continuó SIN esperar a la goroutine")

	// 3) Si main terminara aquí, nunca veríamos el saludo de Luis.
	//
	// Sleep es un parche temporal que solo usamos para este primer ejemplo:
	// hace que main espere lo suficiente para que la goroutine alcance a imprimir.
	time.Sleep(500 * time.Millisecond)

	// Advertencia importante:
	// dormir NO es una forma correcta de sincronizar. Si la goroutine tardara
	// más de 500 ms, el resultado se perdería igual. La solución real es
	// sync.WaitGroup (ejemplo 03) o un channel (carpeta channels).
	fmt.Println("\nmain terminó: el programa se cierra aquí")

	// Idea principal:
	// go inicia trabajo concurrente, pero NO garantiza que ese trabajo termine.
	// Coordinar la espera es responsabilidad del programador.
}
