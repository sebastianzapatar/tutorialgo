// Package main indica que este archivo genera un programa ejecutable.
package main

// fmt permite escribir texto y valores en la consola.
import "fmt"

// main contiene todo el ejemplo de un channel con búfer.
func main() {
	// El segundo argumento de make es la capacidad del búfer.
	// En este caso se pueden guardar hasta 3 strings sin que exista
	// un receptor esperando en ese mismo momento.
	pedidos := make(chan string, 3)

	// Estos tres envíos no bloquean porque todavía hay espacio en el búfer.
	// Por eso no necesitamos crear una goroutine para enviarlos.
	pedidos <- "Ajiaco"        // Ocupa la primera posición del búfer.
	pedidos <- "Bandeja paisa" // Ocupa la segunda posición del búfer.
	pedidos <- "Sancocho"      // Ocupa la tercera posición del búfer.

	// len indica cuántos elementos están esperando dentro del channel.
	// cap indica la capacidad máxima de su búfer.
	fmt.Printf("Elementos esperando: %d\n", len(pedidos))   // Imprime 3.
	fmt.Printf("Capacidad del channel: %d\n", cap(pedidos)) // Imprime 3.

	// Los valores salen en el mismo orden en que fueron enviados (FIFO).
	primerPedido := <-pedidos  // Recibe "Ajiaco" y libera un espacio.
	segundoPedido := <-pedidos // Recibe "Bandeja paisa".
	tercerPedido := <-pedidos  // Recibe "Sancocho"; el búfer queda vacío.

	// Mostramos los tres valores en el orden en que salieron del channel.
	fmt.Println("1.", primerPedido)
	fmt.Println("2.", segundoPedido)
	fmt.Println("3.", tercerPedido)

	// Importante:
	// si intentáramos enviar un cuarto valor antes de recibir alguno,
	// el programa se bloquearía porque el búfer ya estaría lleno.
}
