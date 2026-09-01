// Package main indica que este archivo genera un programa ejecutable.
package main

import (
	// fmt permite mostrar qué worker procesa cada pedido.
	"fmt"
	// sync proporciona WaitGroup para esperar la finalización de los workers.
	"sync"
	// time permite simular el tiempo que tarda la preparación.
	"time"
)

// Pedido es el trabajo que se enviará a los cocineros.
type Pedido struct {
	// Numero identifica el pedido dentro del restaurante.
	Numero int
	// Plato contiene el nombre de la preparación solicitada.
	Plato string
}

// Resultado es la información producida después de procesar un pedido.
type Resultado struct {
	// Pedido conserva todos los datos del trabajo original.
	Pedido Pedido
	// Cocinero indica qué worker procesó el pedido.
	Cocinero int
}

// cocinero representa un worker: recibe trabajos hasta que pedidos se cierre.
func cocinero(
	id int,
	pedidos <-chan Pedido, // Channel que el worker solo puede recibir.
	resultados chan<- Resultado, // Channel que el worker solo puede enviar.
	// Todos los workers comparten este puntero al WaitGroup.
	wg *sync.WaitGroup,
) {
	// Done informa que este worker terminó.
	defer wg.Done()

	// Cada worker comparte el mismo channel de pedidos.
	// Un pedido es recibido por un solo worker, no por todos.
	for pedido := range pedidos {
		// Informamos qué worker obtuvo el trabajo actual.
		fmt.Printf("Cocinero %d prepara el pedido %d\n", id, pedido.Numero)

		// Simulamos el tiempo de preparación.
		time.Sleep(200 * time.Millisecond)

		// Construimos y enviamos el resultado.
		// El envío puede esperar hasta que main esté listo para recibirlo.
		resultados <- Resultado{
			Pedido:   pedido,
			Cocinero: id,
		}
	}

	// Cuando pedidos se cierra y queda vacío, range termina. Después se ejecuta
	// el defer wg.Done() declarado al comienzo de la función.
}

// main construye el pool, envía los trabajos y recoge los resultados.
func main() {
	// pedidos conecta al productor de trabajos con todos los workers.
	pedidos := make(chan Pedido)

	// resultados conecta a todos los workers con la goroutine main.
	resultados := make(chan Resultado)

	// Usaremos exactamente tres cocineros concurrentes.
	const cantidadCocineros = 3

	// El valor cero de WaitGroup está listo para usarse.
	var workers sync.WaitGroup

	// Iniciamos un grupo fijo de workers.
	for id := 1; id <= cantidadCocineros; id++ {
		// Add debe ejecutarse antes de iniciar la goroutine.
		workers.Add(1)

		// Cada iteración crea un worker con un identificador diferente.
		go cocinero(id, pedidos, resultados, &workers)
	}

	// Esta goroutine envía todos los trabajos.
	go func() {
		// El slice funciona como la cola inicial de pedidos del restaurante.
		lista := []Pedido{
			{Numero: 1, Plato: "Ajiaco"},
			{Numero: 2, Plato: "Bandeja paisa"},
			{Numero: 3, Plato: "Sancocho"},
			{Numero: 4, Plato: "Arroz con pollo"},
			{Numero: 5, Plato: "Trucha"},
		}

		// Enviamos cada pedido al channel compartido.
		for _, pedido := range lista {
			// El primer worker disponible recibirá este valor.
			pedidos <- pedido
		}

		// Ya no se enviarán más trabajos.
		// El cierre hace terminar los range de todos los workers.
		close(pedidos)
	}() // Los paréntesis finales ejecutan inmediatamente la función anónima.

	// No podemos cerrar resultados inmediatamente porque los workers todavía
	// podrían intentar enviar. Esta goroutine espera a que todos terminen.
	go func() {
		// Wait se bloquea hasta que cada worker ejecute Done.
		workers.Wait()

		// Solo después de que todos los workers terminan es seguro cerrar resultados.
		close(resultados)
	}() // También iniciamos esta función anónima como una goroutine.

	// main consume resultados hasta que el channel sea cerrado.
	// El orden puede cambiar en cada ejecución porque los workers son concurrentes.
	for resultado := range resultados {
		// Mostramos tanto el trabajo original como el worker responsable.
		fmt.Printf(
			"Pedido %d (%s) terminado por el cocinero %d\n",
			resultado.Pedido.Numero,
			resultado.Pedido.Plato,
			resultado.Cocinero,
		)
	}

	// range solo termina cuando resultados está cerrado y vacío.
	fmt.Println("Todos los pedidos fueron atendidos")
}
