package main

import "testing"

func TestChefPuedeAgregarBuscarYEliminarPlatos(t *testing.T) {
	chef := NuevoChef("Ana", "Comida colombiana")
	chef.AgregarPlato(NuevoPlato("Ajiaco", "Sopa", 26000))

	if chef.CantidadPlatos() != 1 {
		t.Fatalf("se esperaba 1 plato, se obtuvieron %d", chef.CantidadPlatos())
	}

	plato, encontrado := chef.BuscarPlato("AJIACO")
	if !encontrado || plato.Nombre != "Ajiaco" {
		t.Fatal("se esperaba encontrar el plato Ajiaco")
	}

	if !chef.EliminarPlato("ajiaco") {
		t.Fatal("se esperaba poder eliminar el plato Ajiaco")
	}

	if chef.CantidadPlatos() != 0 {
		t.Fatalf("se esperaban 0 platos, se obtuvieron %d", chef.CantidadPlatos())
	}
}

func TestEliminarPlatoInexistente(t *testing.T) {
	chef := NuevoChef("Luis", "Repostería")

	if chef.EliminarPlato("Flan") {
		t.Fatal("no se debe eliminar un plato inexistente")
	}
}

func TestRestaurantePuedeAgregarYBuscarChefs(t *testing.T) {
	restaurante := NuevoRestaurante("Sabor y Arte")
	chef := NuevoChef("Ana Torres", "Comida colombiana")

	if !restaurante.AgregarChef(chef) {
		t.Fatal("se esperaba poder registrar el chef")
	}

	encontrado, existe := restaurante.BuscarChef("ANA TORRES")
	if !existe || encontrado != chef {
		t.Fatal("se esperaba encontrar a Ana Torres")
	}

	if restaurante.AgregarChef(NuevoChef("ana torres", "Repostería")) {
		t.Fatal("no se deben permitir chefs con nombres repetidos")
	}
}
