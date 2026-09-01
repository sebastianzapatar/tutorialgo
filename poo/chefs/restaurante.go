package main

import (
	"fmt"
	"strings"
)

// Restaurante administra los chefs del programa.
type Restaurante struct {
	Nombre string
	chefs  []*Chef
}

// NuevoRestaurante crea un restaurante sin chefs registrados.
func NuevoRestaurante(nombre string) *Restaurante {
	return &Restaurante{
		Nombre: nombre,
		chefs:  make([]*Chef, 0),
	}
}

// AgregarChef registra un chef. No permite nombres repetidos.
func (r *Restaurante) AgregarChef(chef *Chef) bool {
	if _, encontrado := r.BuscarChef(chef.Nombre); encontrado {
		return false
	}

	r.chefs = append(r.chefs, chef)
	return true
}

// BuscarChef busca un chef por nombre sin distinguir mayúsculas y minúsculas.
func (r Restaurante) BuscarChef(nombre string) (*Chef, bool) {
	for _, chef := range r.chefs {
		if strings.EqualFold(chef.Nombre, nombre) {
			return chef, true
		}
	}

	return nil, false
}

// ListarChefs muestra todos los chefs registrados.
func (r Restaurante) ListarChefs() {
	fmt.Printf("\n=== CHEFS DE %s ===\n", r.Nombre)

	if len(r.chefs) == 0 {
		fmt.Println("No hay chefs registrados.")
		return
	}

	for indice, chef := range r.chefs {
		fmt.Printf("%d. ", indice+1)
		chef.Mostrar()
	}
}
