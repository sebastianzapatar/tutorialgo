// Package main indica que este archivo genera un programa ejecutable.
package main

// fmt permite mostrar mensajes en la consola.
import "fmt"

// chan<- string indica que la función solamente puede enviar strings.
func publicar(titulo string, salida chan<- string) {
	// Construimos el valor que será enviado al receptor.
	mensaje := "Obra publicada: " + titulo

	// El envío espera hasta que otra goroutine reciba el mensaje.
	salida <- mensaje
}

// main crea el channel, inicia la goroutine y recibe su resultado.
func main() {
	// Channel sin búfer: emisor y receptor deben sincronizarse.
	mensajes := make(chan string)

	// La palabra go inicia una nueva goroutine.
	go publicar("La aventura de Gopher", mensajes)

	// main espera aquí hasta recibir un mensaje.
	mensaje := <-mensajes

	// Finalmente mostramos en consola el valor recibido.
	fmt.Println(mensaje)
}
