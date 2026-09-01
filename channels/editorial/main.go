// Package main indica que este archivo genera un programa ejecutable.
package main

import (
	// fmt permite mostrar el avance y los resultados en la consola.
	"fmt"
	// sync proporciona WaitGroup para coordinar las goroutines.
	"sync"
	// time permite simular análisis con duraciones diferentes.
	"time"
)

// Mangaka representa al autor de una obra.
type Mangaka struct {
	// Nombre identifica al autor.
	Nombre string
}

// Obra contiene la información que analizarán las goroutines.
type Obra struct {
	// Titulo identifica la obra analizada.
	Titulo string
	// Capitulos se utiliza para calcular la duración y la clasificación.
	Capitulos int
	// Autor apunta al Mangaka relacionado con esta obra.
	Autor *Mangaka
}

// Resultado es el dato que se enviará mediante el channel.
type Resultado struct {
	// Titulo copia el título de la obra procesada.
	Titulo string
	// Autor contiene el nombre del autor.
	Autor string
	// Clasificacion indica si la obra es corta, mediana o extensa.
	Clasificacion string
}

// analizarObra se ejecuta concurrentemente.
// resultados es un channel que solamente permite enviar valores.
func analizarObra(
	// obra apunta al objeto que procesará esta goroutine.
	obra *Obra,
	// resultados es de solo envío para evitar recepciones accidentales.
	resultados chan<- Resultado,
	// wg permite notificar que el análisis terminó.
	wg *sync.WaitGroup,
) {
	// Done disminuye el contador del WaitGroup cuando termina la función.
	defer wg.Done()

	// Informamos cuál trabajo comenzó; el orden puede variar entre ejecuciones.
	fmt.Println("Analizando:", obra.Titulo)

	// Simulamos que cada análisis puede tomar un tiempo diferente.
	// El operador % obtiene el residuo y produce duraciones entre 300 y 900 ms.
	duracion := time.Duration(obra.Capitulos%3+1) * 300 * time.Millisecond

	// Sleep detiene únicamente esta goroutine durante la duración calculada.
	time.Sleep(duracion)

	// Todas las obras comienzan con la clasificación más corta.
	clasificacion := "Corta"

	// Luego ajustamos la clasificación según la cantidad de capítulos.
	if obra.Capitulos >= 100 {
		clasificacion = "Extensa"
	} else if obra.Capitulos >= 50 {
		clasificacion = "Mediana"
	}

	// La goroutine produce y envía un resultado.
	resultados <- Resultado{
		Titulo:        obra.Titulo,
		Autor:         obra.Autor.Nombre,
		Clasificacion: clasificacion,
	}
}

// main construye los datos, inicia los análisis y recoge sus resultados.
func main() {
	// Creamos los autores. & obtiene un puntero a cada struct.
	naoko := &Mangaka{Nombre: "Naoko Takeuchi"}
	hiromu := &Mangaka{Nombre: "Hiromu Arakawa"}

	// Este slice contiene las obras que se procesarán concurrentemente.
	obras := []*Obra{
		{
			Titulo:    "Sailor Moon",
			Capitulos: 60,
			Autor:     naoko,
		},
		{
			Titulo:    "Fullmetal Alchemist",
			Capitulos: 116,
			Autor:     hiromu,
		},
		{
			Titulo:    "Silver Spoon",
			Capitulos: 131,
			Autor:     hiromu,
		},
	}

	// Channel sin búfer por el que viajarán los resultados.
	resultados := make(chan Resultado)

	// WaitGroup lleva la cuenta de las goroutines pendientes.
	// El valor cero de WaitGroup está listo para utilizarse.
	var wg sync.WaitGroup

	// Creamos una goroutine independiente para cada obra.
	for _, obra := range obras {
		// Add registra un trabajo antes de iniciar la goroutine.
		wg.Add(1)

		// Cada llamada recibe la obra de la iteración actual.
		go analizarObra(obra, resultados, &wg)
	}

	// Esta goroutine espera todos los análisis y luego cierra el channel.
	go func() {
		// Wait se desbloquea cuando todos los análisis ejecutan Done.
		wg.Wait()

		// Ya ningún productor enviará valores, por lo que cerrar es seguro.
		close(resultados)
	}() // Ejecutamos inmediatamente la función anónima como goroutine.

	// range recibe valores hasta que resultados se cierra.
	for resultado := range resultados {
		// Mostramos cada resultado tan pronto como llega.
		fmt.Printf(
			"%s — %s — %s\n",
			resultado.Titulo,
			resultado.Autor,
			resultado.Clasificacion,
		)
	}

	// Este mensaje confirma que el channel ya se cerró y quedó vacío.
	fmt.Println("Todos los análisis terminaron")
}
