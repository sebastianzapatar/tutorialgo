package main

import "fmt"

// Mangaka representa al autor de una o varias obras.
type Mangaka struct {
	Nombre string
	Pais   string
	Obras  []*Obra
}

// Obra representa un manga creado por un mangaka.
type Obra struct {
	Titulo    string
	Genero    string
	Capitulos int
	Autor     *Mangaka
}

// CrearObra construye una obra y la relaciona con el mangaka.
// El receiver es un puntero porque el método modifica el slice Obras.
func (m *Mangaka) CrearObra(titulo, genero string, capitulos int) *Obra {
	nuevaObra := &Obra{
		Titulo:    titulo,
		Genero:    genero,
		Capitulos: capitulos,
		Autor:     m,
	}

	m.Obras = append(m.Obras, nuevaObra)
	return nuevaObra
}

// TotalCapitulos suma los capítulos de todas las obras del mangaka.
// El receiver es por valor porque este método solamente consulta información.
func (m Mangaka) TotalCapitulos() int {
	total := 0

	for _, obra := range m.Obras {
		total += obra.Capitulos
	}

	return total
}

// Resumen devuelve una descripción sencilla de la obra.
func (o Obra) Resumen() string {
	return fmt.Sprintf(
		"%s — %s (%d capítulos)",
		o.Titulo,
		o.Autor.Nombre,
		o.Capitulos,
	)
}


