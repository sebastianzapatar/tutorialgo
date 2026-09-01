// Package main indica que este archivo genera un programa ejecutable.
package main

// fmt permite mostrar el estado de los platos en la consola.
import "fmt"

// cocinarPlatos produce varios valores y los envía por el channel.
// nombres contiene los datos de entrada y platosListos es de solo envío.
func cocinarPlatos(nombres []string, platosListos chan<- string) {
	// Quien envía los datos es quien debe cerrar el channel.
	// defer hace que close se ejecute justo antes de terminar la función.
	defer close(platosListos)

	// range recorre todos los nombres del slice.
	// El guion bajo ignora el índice porque en este caso no lo necesitamos.
	for _, nombre := range nombres {
		// Cada iteración envía un nuevo string al consumidor.
		platosListos <- "Plato listo: " + nombre
	}

	// Cerrar NO elimina los valores pendientes.
	// El receptor todavía podrá consumir todo lo que ya fue enviado.
}

// main prepara los datos, inicia el productor y consume sus mensajes.
func main() {
	// Creamos un slice con los nombres que la goroutine debe procesar.
	platos := []string{
		"Ajiaco",
		"Bandeja paisa",
		"Arroz con pollo",
	}

	// Este channel sin búfer comunicará la goroutine con main.
	platosListos := make(chan string)

	// La producción ocurre de manera concurrente.
	go cocinarPlatos(platos, platosListos)

	// range recibe valores hasta que el channel es cerrado y queda vacío.
	// Si el productor nunca hiciera close, este ciclo esperaría para siempre.
	for plato := range platosListos {
		// plato contiene el valor recibido en la iteración actual.
		fmt.Println(plato)
	}

	// Esta línea solo se alcanza después de que range detecta el cierre.
	fmt.Println("La cocina terminó todos los platos")
}
