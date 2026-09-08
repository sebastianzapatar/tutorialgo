// Package main indica que este archivo genera un programa ejecutable.
package main

import (
	// fmt permite mostrar el avance de cada tarea.
	"fmt"
	// sync contiene WaitGroup, la herramienta para esperar goroutines.
	"sync"
	// time permite simular el tiempo que tarda cada preparación.
	"time"
)

// preparar hace el trabajo de una goroutine y avisa cuándo terminó.
//
// wg es un PUNTERO (*sync.WaitGroup) y esto es obligatorio:
// si se recibiera por valor, cada goroutine modificaría su propia copia
// del contador y main esperaría para siempre.
func preparar(id int, plato string, wg *sync.WaitGroup) {
	// defer aplaza la ejecución de Done hasta que la función termine,
	// sin importar por cuál return o panic salga.
	// Es la forma segura de garantizar que el contador siempre baje.
	defer wg.Done()

	// Mostramos el inicio para ver que las tareas arrancan casi juntas.
	fmt.Printf("Cocinero %d empezó %s\n", id, plato)

	// Simulamos duraciones distintas para cada cocinero.
	time.Sleep(time.Duration(id) * 200 * time.Millisecond)

	// Al terminar esta línea se ejecuta el defer wg.Done() de arriba.
	fmt.Printf("Cocinero %d terminó %s\n", id, plato)
}

// main coordina el grupo de goroutines con un WaitGroup.
func main() {
	// El valor cero de WaitGroup ya está listo para usarse:
	// no hace falta make ni new. Su contador empieza en 0.
	var wg sync.WaitGroup

	// Estos son los trabajos que se repartirán.
	platos := []string{"Ajiaco", "Bandeja paisa", "Sancocho"}

	for indice, plato := range platos {
		// Add(1) sube el contador ANTES de lanzar la goroutine.
		//
		// Hacerlo dentro de la goroutine sería un error clásico: main podría
		// llegar a Wait() con el contador todavía en 0 y no esperaría nada.
		wg.Add(1)

		// &wg entrega la dirección de memoria del WaitGroup.
		// Así las tres goroutines comparten el MISMO contador.
		go preparar(indice+1, plato, &wg)
	}

	// Mientras tanto main puede hacer otras cosas.
	fmt.Println("main: los pedidos ya fueron repartidos")

	// Wait bloquea a main hasta que el contador llegue a 0,
	// es decir, hasta que las tres goroutines ejecuten su Done.
	//
	// Esto reemplaza al time.Sleep de los ejemplos anteriores:
	// no adivina un tiempo, espera exactamente lo necesario.
	wg.Wait()

	// Esta línea tiene la garantía de ejecutarse al final.
	fmt.Println("main: todos los platos están listos")

	// Reglas para no equivocarse con WaitGroup:
	// 1. Add antes de lanzar la goroutine, nunca dentro de ella.
	// 2. Un Done por cada Add, preferiblemente con defer.
	// 3. Pasarlo siempre por puntero.
	// 4. WaitGroup coordina el CUÁNDO terminan, no transporta resultados;
	//    para eso se usan los channels.
}
