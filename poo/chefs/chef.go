package main

import (
	"fmt"
	"strings"
)

// Chef representa a un chef que puede tener varios platos.
// platos empieza con minúscula para que solo pueda modificarse mediante métodos.
type Chef struct {
	Nombre       string
	Especialidad string
	platos       []Plato
}

// NuevoChef construye un chef sin platos registrados.
func NuevoChef(nombre, especialidad string) *Chef {
	return &Chef{
		Nombre:       nombre,
		Especialidad: especialidad,
		platos:       make([]Plato, 0),
	}
}

// AgregarPlato inserta un plato en la lista del chef.
// Se usa *Chef porque este método modifica al chef.
func (c *Chef) AgregarPlato(plato Plato) {
	c.platos = append(c.platos, plato)
}

// ListarPlatos muestra todos los platos del chef.
func (c Chef) ListarPlatos() {
	fmt.Printf("\nPlatos de %s:\n", c.Nombre)

	if len(c.platos) == 0 {
		fmt.Println("  No tiene platos registrados.")
		return
	}

	for indice, plato := range c.platos {
		fmt.Printf("  %d. %s\n", indice+1, plato.Mostrar())
	}
}

// BuscarPlato busca por nombre sin distinguir entre mayúsculas y minúsculas.
func (c Chef) BuscarPlato(nombre string) (Plato, bool) {
	for _, plato := range c.platos {
		if strings.EqualFold(plato.Nombre, nombre) {
			return plato, true
		}
	}

	return Plato{}, false
}

// EliminarPlato elimina el primer plato que coincida con el nombre.
func (c *Chef) EliminarPlato(nombre string) bool {
	for indice, plato := range c.platos {
		if strings.EqualFold(plato.Nombre, nombre) {
			c.platos = append(c.platos[:indice], c.platos[indice+1:]...)
			return true
		}
	}

	return false
}

// CantidadPlatos devuelve cuántos platos tiene registrados el chef.
func (c Chef) CantidadPlatos() int {
	return len(c.platos)
}

// Mostrar presenta la información general del chef.
func (c Chef) Mostrar() {
	fmt.Printf(
		"Chef: %s | Especialidad: %s | Cantidad de platos: %d\n",
		c.Nombre,
		c.Especialidad,
		c.CantidadPlatos(),
	)
}
