// Package main indica que este archivo genera un programa ejecutable.
package main

// fmt permite mostrar información en la consola.
import "fmt"

// enviarPedido recibe un channel de tipo chan<- string.
//
// La flecha después de chan significa que este channel es SOLO DE SALIDA:
// esta función puede enviar mensajes, pero no puede recibirlos.
func enviarPedido(salida chan<- string) {
	// := crea la variable mensaje e infiere que su tipo es string.
	mensaje := "Pedido listo: bandeja paisa"

	// Enviamos un valor al channel usando <-.
	//
	// Como el channel no tiene búfer, esta línea espera hasta que otra
	// goroutine esté lista para recibir el mensaje.
	salida <- mensaje
}

// main es el punto donde comienza la ejecución del programa.
func main() {
	// make crea un channel que transporta valores string.
	// Este channel NO tiene búfer.
	pedidos := make(chan string)

	// La palabra go ejecuta enviarPedido en una goroutine nueva.
	// Esto permite que main continúe hasta la operación de recepción.
	go enviarPedido(pedidos)

	// La flecha antes del channel significa recibir un valor.
	// main espera aquí hasta que enviarPedido envíe el mensaje.
	mensaje := <-pedidos

	// Mostramos en consola el valor que acabamos de recibir.
	fmt.Println(mensaje)

	// Idea principal:
	// un channel sin búfer sincroniza al emisor con el receptor.
}
