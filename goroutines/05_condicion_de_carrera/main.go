// Package main indica que este archivo genera un programa ejecutable.
package main

import (
	// fmt permite comparar los totales obtenidos.
	"fmt"
	// sync aporta WaitGroup y Mutex.
	"sync"
	// sync/atomic ofrece operaciones indivisibles sobre números.
	"sync/atomic"
)

// cantidadGoroutines define cuántas goroutines suman al mismo tiempo.
const cantidadGoroutines = 1000

// sumarSinProteccion demuestra el error más común de la concurrencia.
func sumarSinProteccion() int {
	// Esta variable es compartida por TODAS las goroutines.
	contador := 0

	var wg sync.WaitGroup

	for i := 0; i < cantidadGoroutines; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			// contador++ parece una sola instrucción, pero en realidad son tres:
			//   1. leer el valor actual de contador
			//   2. sumarle 1
			//   3. escribir el resultado en contador
			//
			// Si dos goroutines leen 41 al mismo tiempo, ambas escriben 42
			// y una suma se pierde. Eso es una CONDICIÓN DE CARRERA.
			contador++
		}()
	}

	wg.Wait()

	// El total casi nunca será 1000 y cambia en cada ejecución.
	return contador
}

// sumarConMutex protege la sección crítica con un candado.
func sumarConMutex() int {
	contador := 0

	// Mutex significa "exclusión mutua": solo una goroutine a la vez
	// puede tener el candado abierto. Su valor cero ya está listo para usarse.
	var candado sync.Mutex

	var wg sync.WaitGroup

	for i := 0; i < cantidadGoroutines; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			// Lock espera si otra goroutine tiene el candado.
			candado.Lock()

			// Unlock con defer garantiza liberar el candado aunque ocurra
			// un error. Olvidar el Unlock deja el programa bloqueado (deadlock).
			defer candado.Unlock()

			// Esta línea es la SECCIÓN CRÍTICA: el trozo de código que solo
			// puede ejecutar una goroutine a la vez.
			contador++
		}()
	}

	wg.Wait()

	// Ahora el resultado es exactamente 1000, siempre.
	return contador
}

// sumarConAtomic usa la alternativa más liviana para contadores simples.
func sumarConAtomic() int64 {
	// atomic.Int64 es un entero preparado para uso concurrente.
	var contador atomic.Int64

	var wg sync.WaitGroup

	for i := 0; i < cantidadGoroutines; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			// Add ejecuta leer, sumar y escribir como una sola operación
			// indivisible. No necesita candado y es más rápido que un Mutex,
			// pero solo sirve para operaciones simples sobre un número.
			contador.Add(1)
		}()
	}

	wg.Wait()

	// Load lee el valor final de forma segura.
	return contador.Load()
}

// main compara las tres estrategias.
func main() {
	fmt.Println("Esperado en los tres casos:", cantidadGoroutines)
	fmt.Println("Sin protección:", sumarSinProteccion(), "<- suele estar mal")
	fmt.Println("Con sync.Mutex:", sumarConMutex())
	fmt.Println("Con atomic:    ", sumarConAtomic())

	// Cómo detectar estos errores automáticamente:
	//
	//   go run -race ./goroutines/05_condicion_de_carrera
	//
	// El detector de carreras de Go señala el archivo y la línea exacta
	// donde dos goroutines tocan la misma memoria sin sincronización.
	// Úsalo siempre durante las pruebas: una condición de carrera puede
	// pasar desapercibida mil veces y fallar justo en producción.
	fmt.Println("\nEjecuta con -race para ver el reporte del detector de carreras.")
}
