package chanels

import "fmt"

// chan<- string indica que la función solamente puede enviar strings.
func publicar(titulo string, salida chan<- string) {
	mensaje := "Obra publicada: " + titulo

	// El envío espera hasta que otra goroutine reciba el mensaje.
	salida <- mensaje
}

func main2() {
	// Channel sin búfer: emisor y receptor deben sincronizarse.
	mensajes := make(chan string)

	// La palabra go inicia una nueva goroutine.
	go publicar("La aventura de Gopher", mensajes)

	// main espera aquí hasta recibir un mensaje.
	mensaje := <-mensajes

	fmt.Println(mensaje)
}
