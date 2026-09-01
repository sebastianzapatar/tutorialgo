package main

import "fmt"

// Plato representa un plato preparado por un chef.
type Plato struct {
	Nombre    string
	Categoria string
	Precio    float64
}

// NuevoPlato crea un plato con sus datos principales.
func NuevoPlato(nombre, categoria string, precio float64) Plato {
	return Plato{
		Nombre:    nombre,
		Categoria: categoria,
		Precio:    precio,
	}
}

// Mostrar devuelve los datos del plato en una sola cadena.
func (p Plato) Mostrar() string {
	return fmt.Sprintf(
		"%s | Categoría: %s | Precio: $%.2f",
		p.Nombre,
		p.Categoria,
		p.Precio,
	)
}
