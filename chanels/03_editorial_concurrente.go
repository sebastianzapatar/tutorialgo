package chanels

import (
	"fmt"
	"sync"
	"time"
)

// Mangaka representa al autor de una obra.
type Mangaka struct {
	Nombre string
}

// Obra contiene la información que analizarán las goroutines.
type Obra struct {
	Titulo    string
	Capitulos int
	Autor     *Mangaka
}

// Resultado es el dato que se enviará mediante el channel.
type Resultado struct {
	Titulo        string
	Autor         string
	Clasificacion string
}

// analizarObra se ejecutará concurrentemente.
// resultados es un channel que solamente permite enviar valores.
func analizarObra(
	obra *Obra,
	resultados chan<- Resultado,
	wg *sync.WaitGroup,
) {
	// Done disminuye el contador del WaitGroup cuando termina la función.
	defer wg.Done()

	fmt.Println("Analizando:", obra.Titulo)

	// Simulamos que cada análisis puede tomar un tiempo diferente.
	duracion := time.Duration(obra.Capitulos%3+1) * 300 * time.Millisecond
	time.Sleep(duracion)

	clasificacion := "Corta"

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

func main() {
	naoko := &Mangaka{Nombre: "Naoko Takeuchi"}
	hiromu := &Mangaka{Nombre: "Hiromu Arakawa"}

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

	// WaitGroup llevará la cuenta de las goroutines pendientes.
	var wg sync.WaitGroup

	for _, obra := range obras {
		wg.Add(1)
		go analizarObra(obra, resultados, &wg)
	}

	// Esta goroutine espera todos los análisis y luego cierra el channel.
	go func() {
		wg.Wait()
		close(resultados)
	}()

	// range recibe valores hasta que resultados sea cerrado.
	for resultado := range resultados {
		fmt.Printf(
			"%s — %s — %s\n",
			resultado.Titulo,
			resultado.Autor,
			resultado.Clasificacion,
		)
	}

	fmt.Println("Todos los análisis terminaron")
}
