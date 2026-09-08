// Package main indica que este archivo genera un programa ejecutable.
package main

import (
	// fmt permite mostrar el avance en consola.
	"fmt"
	// strings permite transformar el texto de cada tarea.
	"strings"
	// sync aporta WaitGroup para esperar a todas las goroutines.
	"sync"
	// time permite simular el tiempo de trabajo.
	"time"
)

// main muestra el patrón más frecuente en código real de Go:
// goroutines anónimas coordinadas con un WaitGroup.
func main() {
	// Los ingredientes son las tareas que se procesarán en paralelo.
	ingredientes := []string{"papa", "maiz", "pollo", "guascas"}

	// resultados guarda la salida de cada goroutine.
	// make crea el slice con la misma longitud que la entrada.
	resultados := make([]string, len(ingredientes))

	// wg cuenta cuántas goroutines faltan por terminar.
	var wg sync.WaitGroup

	for indice, ingrediente := range ingredientes {
		// Registramos la tarea antes de iniciarla.
		wg.Add(1)

		// func(...) { ... }(...) declara y ejecuta una función anónima.
		// La palabra go la convierte en goroutine.
		//
		// Recibe i y texto como PARÁMETROS en lugar de leer las variables
		// del ciclo directamente. Es la forma explícita y a prueba de errores
		// de darle a cada goroutine su propia copia de los datos.
		go func(i int, texto string) {
			// Aquí no usamos puntero: la función anónima ve la variable wg
			// del ámbito exterior gracias al closure. Es la misma variable,
			// no una copia, por eso el contador funciona bien.
			defer wg.Done()

			// Simulamos trabajo real.
			time.Sleep(150 * time.Millisecond)

			// ToUpper devuelve el texto en mayúsculas.
			procesado := strings.ToUpper(texto)

			// Cada goroutine escribe SOLO en su propia posición del slice.
			// Como no hay dos goroutines tocando el mismo índice, esta
			// escritura concurrente es segura y no necesita candado (mutex).
			resultados[i] = fmt.Sprintf("%d. %s listo", i+1, procesado)
		}(indice, ingrediente) // Estos son los argumentos que recibe la goroutine.
	}

	// main espera a que las cuatro goroutines terminen.
	wg.Wait()

	// Después de Wait tenemos la garantía de que el slice está completo.
	// Además el resultado sale ORDENADO, aunque las goroutines hayan
	// terminado en cualquier orden: cada una escribió en su índice fijo.
	fmt.Println("Preparación terminada:")
	for _, resultado := range resultados {
		fmt.Println(" ", resultado)
	}

	// Idea principal:
	// escribir en posiciones distintas de un slice compartido es seguro.
	// Escribir todas en la MISMA variable no lo es: ese caso se estudia
	// en el ejemplo 05 (condición de carrera).
}
