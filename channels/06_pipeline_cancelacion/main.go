// Package main indica que este archivo genera un programa ejecutable.
package main

import (
	// context permite enviar una señal de cancelación a varias goroutines.
	"context"
	// fmt permite construir textos y mostrar el avance del pipeline.
	"fmt"
	// sync proporciona WaitGroup para esperar todas las etapas concurrentes.
	"sync"
	// time permite simular el tiempo de preparación de cada plato.
	"time"
)

// Pedido es el valor que entra al pipeline.
type Pedido struct {
	// Numero identifica el pedido que está recorriendo el pipeline.
	Numero int
}

// PlatoListo es el valor transformado que sale del pipeline.
type PlatoListo struct {
	// Pedido permite relacionar el resultado con su entrada original.
	Pedido int
	// Nombre es el dato producido durante la transformación.
	Nombre string
}

// generarPedidos es la primera etapa del pipeline.
//
// Devuelve un channel de solo lectura (<-chan Pedido). De esta manera, quien
// llama la función puede recibir pedidos, pero no puede enviar valores por error.
func generarPedidos(
	// ctx comunica si esta etapa debe cancelar su trabajo.
	ctx context.Context,
	// cantidad define cuántos pedidos se intentarían generar normalmente.
	cantidad int,
	// etapas permite avisar cuándo termina esta goroutine.
	etapas *sync.WaitGroup,
) <-chan Pedido {
	// salida conectará esta etapa con la siguiente etapa del pipeline.
	salida := make(chan Pedido)

	// Registramos esta etapa antes de iniciar su goroutine.
	etapas.Add(1)

	go func() {
		// Done reduce en uno el contador del WaitGroup al terminar.
		defer etapas.Done()

		// Esta etapa creó salida, por eso también es responsable de cerrarlo.
		defer close(salida)

		// Generamos números consecutivos desde 1 hasta cantidad.
		for numero := 1; numero <= cantidad; numero++ {
			// Convertimos el número actual en un objeto Pedido.
			pedido := Pedido{Numero: numero}

			// El select permite enviar normalmente o abandonar el trabajo si
			// alguien cancela el contexto.
			select {
			case salida <- pedido:
				// Este caso confirma que la siguiente etapa recibió el pedido.
				fmt.Println("Pedido generado:", numero)
			case <-ctx.Done():
				// Done se cierra cuando main llama a cancelar().
				fmt.Println("Generador cancelado")
				return
			}
		}
	}()

	// Retornamos inmediatamente el channel; la goroutine trabajará en paralelo.
	return salida
}

// prepararPlatos es la segunda etapa del pipeline.
// Recibe pedidos, los transforma y produce platos listos.
func prepararPlatos(
	// ctx transporta la misma señal de cancelación usada por el generador.
	ctx context.Context,
	// entrada recibe los valores producidos por generarPedidos.
	entrada <-chan Pedido,
	// etapas registra cuándo termina esta segunda goroutine.
	etapas *sync.WaitGroup,
) <-chan PlatoListo {
	// Cada etapa crea un channel diferente para sus propios resultados.
	salida := make(chan PlatoListo)

	// Sumamos esta etapa al contador antes de iniciar la goroutine.
	etapas.Add(1)

	// La función anónima contiene el trabajo concurrente de esta etapa.
	go func() {
		// Al salir, notificamos al WaitGroup que esta etapa terminó.
		defer etapas.Done()

		// La etapa productora siempre cierra su propio channel de salida.
		defer close(salida)

		// El ciclo no conoce de antemano cuántos pedidos recibirá.
		for {
			// pedido guardará el siguiente valor recibido.
			var pedido Pedido

			// abierto será false cuando el generador cierre entrada.
			var abierto bool

			// Primero esperamos un pedido o una cancelación.
			select {
			case pedido, abierto = <-entrada:
				// La recepción de dos valores permite comprobar si el channel cerró.
				if !abierto {
					// La etapa anterior terminó: ya no hay más trabajo.
					return
				}
			case <-ctx.Done():
				// También podemos cancelar mientras esperamos una nueva entrada.
				fmt.Println("Cocina cancelada antes de recibir otro pedido")
				return
			}

			// Simulamos una preparación que también puede ser cancelada.
			select {
			case <-time.After(200 * time.Millisecond):
				// El tiempo de preparación terminó normalmente.
			case <-ctx.Done():
				// No es necesario esperar los 200 ms completos si ya hubo cancelación.
				fmt.Println("Cocina cancelada durante una preparación")
				return
			}

			// Transformamos el Pedido de entrada en un PlatoListo de salida.
			plato := PlatoListo{
				Pedido: pedido.Numero,
				Nombre: fmt.Sprintf("Plato especial #%d", pedido.Numero),
			}

			// Al enviar también escuchamos la cancelación. Esto evita que la
			// goroutine quede bloqueada si el consumidor deja de recibir.
			select {
			case salida <- plato:
				// La entrega terminó correctamente; volvemos al inicio del ciclo.
			case <-ctx.Done():
				fmt.Println("Cocina cancelada antes de entregar un plato")
				return
			}
		}
	}()

	// El consumidor puede comenzar a recibir mientras la goroutine produce.
	return salida
}

// main conecta las etapas, consume tres resultados y cancela el trabajo restante.
func main() {
	// context.WithCancel crea una señal que puede compartirse entre todas
	// las etapas concurrentes del pipeline.
	ctx, cancelar := context.WithCancel(context.Background())

	// defer garantiza la liberación del contexto incluso si main cambia después.
	defer cancelar()

	// Este WaitGroup contará las dos etapas concurrentes.
	var etapas sync.WaitGroup

	// Conectamos las etapas:
	// generarPedidos -> channel de pedidos -> prepararPlatos -> channel de platos.
	pedidos := generarPedidos(ctx, 10, &etapas)
	platosListos := prepararPlatos(ctx, pedidos, &etapas)

	// recibidos lleva la cuenta de resultados consumidos por main.
	recibidos := 0

	// range continúa hasta que prepararPlatos cierre platosListos.
	for plato := range platosListos {
		// Mostramos el resultado que acaba de salir del pipeline.
		fmt.Printf("Recibido: pedido %d, %s\n", plato.Pedido, plato.Nombre)

		// Incrementamos el contador después de consumir correctamente el valor.
		recibidos++

		// Detenemos el ejemplo cuando ya se recibieron tres platos.
		if recibidos == 3 {
			// Simulamos que el restaurante solo necesita los primeros 3 platos.
			// La cancelación avisa a TODAS las etapas que deben detenerse.
			fmt.Println("Se alcanzó el límite. Cancelando el resto del trabajo...")
			// Esta llamada cierra ctx.Done() para todas las etapas.
			cancelar()
		}
	}

	// Esperamos explícitamente a que ambas etapas confirmen su finalización.
	// Así el programa no solo cancela el trabajo: también termina ordenadamente.
	etapas.Wait()

	// Gracias a la cancelación, al cierre de channels y al WaitGroup, ninguna
	// goroutine queda esperando indefinidamente.
	fmt.Println("Pipeline terminado de forma segura")
}
