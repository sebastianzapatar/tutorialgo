package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func mostrarMenu() {
	fmt.Println("\n========== MENÚ ==========")
	fmt.Println("1. Registrar chef")
	fmt.Println("2. Agregar plato a un chef")
	fmt.Println("3. Listar chefs")
	fmt.Println("4. Mostrar platos de un chef")
	fmt.Println("5. Buscar un plato")
	fmt.Println("6. Eliminar un plato")
	fmt.Println("0. Salir")
}

// leerTexto utiliza Scanner para permitir entradas que contienen espacios.
func leerTexto(lector *bufio.Scanner, mensaje string) (string, bool) {
	for {
		fmt.Print(mensaje)
		if !lector.Scan() {
			return "", false
		}

		texto := strings.TrimSpace(lector.Text())
		if texto != "" {
			return texto, true
		}

		fmt.Println("El texto no puede estar vacío.")
	}
}

func leerEntero(lector *bufio.Scanner, mensaje string) (int, bool) {
	for {
		texto, continuar := leerTexto(lector, mensaje)
		if !continuar {
			return 0, false
		}

		numero, err := strconv.Atoi(texto)
		if err == nil {
			return numero, true
		}

		fmt.Println("Ingrese un número entero válido.")
	}
}

func leerPrecio(lector *bufio.Scanner, mensaje string) (float64, bool) {
	for {
		texto, continuar := leerTexto(lector, mensaje)
		if !continuar {
			return 0, false
		}

		// También permite escribir decimales con coma, por ejemplo: 12500,50.
		texto = strings.Replace(texto, ",", ".", 1)
		precio, err := strconv.ParseFloat(texto, 64)
		if err == nil && precio >= 0 {
			return precio, true
		}

		fmt.Println("Ingrese un precio válido, mayor o igual que cero.")
	}
}

func registrarChef(lector *bufio.Scanner, restaurante *Restaurante) bool {
	nombre, continuar := leerTexto(lector, "Nombre del chef: ")
	if !continuar {
		return false
	}

	especialidad, continuar := leerTexto(lector, "Especialidad: ")
	if !continuar {
		return false
	}

	if restaurante.AgregarChef(NuevoChef(nombre, especialidad)) {
		fmt.Println("Chef registrado correctamente.")
	} else {
		fmt.Println("Ya existe un chef con ese nombre.")
	}

	return true
}

func seleccionarChef(lector *bufio.Scanner, restaurante *Restaurante) (*Chef, bool) {
	nombre, continuar := leerTexto(lector, "Nombre del chef: ")
	if !continuar {
		return nil, false
	}

	chef, encontrado := restaurante.BuscarChef(nombre)
	if !encontrado {
		fmt.Println("No se encontró un chef con ese nombre.")
		return nil, true
	}

	return chef, true
}

func agregarPlato(lector *bufio.Scanner, restaurante *Restaurante) bool {
	chef, continuar := seleccionarChef(lector, restaurante)
	if !continuar || chef == nil {
		return continuar
	}

	nombre, continuar := leerTexto(lector, "Nombre del plato: ")
	if !continuar {
		return false
	}

	categoria, continuar := leerTexto(lector, "Categoría: ")
	if !continuar {
		return false
	}

	precio, continuar := leerPrecio(lector, "Precio: ")
	if !continuar {
		return false
	}

	chef.AgregarPlato(NuevoPlato(nombre, categoria, precio))
	fmt.Println("Plato agregado correctamente.")
	return true
}

func mostrarPlatos(lector *bufio.Scanner, restaurante *Restaurante) bool {
	chef, continuar := seleccionarChef(lector, restaurante)
	if continuar && chef != nil {
		chef.ListarPlatos()
	}
	return continuar
}

func buscarPlato(lector *bufio.Scanner, restaurante *Restaurante) bool {
	chef, continuar := seleccionarChef(lector, restaurante)
	if !continuar || chef == nil {
		return continuar
	}

	nombre, continuar := leerTexto(lector, "Nombre del plato que desea buscar: ")
	if !continuar {
		return false
	}

	plato, encontrado := chef.BuscarPlato(nombre)
	if encontrado {
		fmt.Println("Plato encontrado:", plato.Mostrar())
	} else {
		fmt.Println("El chef no tiene un plato con ese nombre.")
	}

	return true
}

func eliminarPlato(lector *bufio.Scanner, restaurante *Restaurante) bool {
	chef, continuar := seleccionarChef(lector, restaurante)
	if !continuar || chef == nil {
		return continuar
	}

	nombre, continuar := leerTexto(lector, "Nombre del plato que desea eliminar: ")
	if !continuar {
		return false
	}

	if chef.EliminarPlato(nombre) {
		fmt.Println("Plato eliminado correctamente.")
	} else {
		fmt.Println("El chef no tiene un plato con ese nombre.")
	}

	return true
}

func main() {
	lector := bufio.NewScanner(os.Stdin)
	restaurante := NuevoRestaurante("Sabor y Arte")

	fmt.Println("Bienvenido al sistema de chefs y platos")

	for {
		mostrarMenu()
		opcion, continuar := leerEntero(lector, "Seleccione una opción: ")
		if !continuar {
			fmt.Println("\nEntrada finalizada.")
			return
		}

		switch opcion {
		case 1:
			continuar = registrarChef(lector, restaurante)
		case 2:
			continuar = agregarPlato(lector, restaurante)
		case 3:
			restaurante.ListarChefs()
		case 4:
			continuar = mostrarPlatos(lector, restaurante)
		case 5:
			continuar = buscarPlato(lector, restaurante)
		case 6:
			continuar = eliminarPlato(lector, restaurante)
		case 0:
			fmt.Println("Gracias por usar el programa.")
			return
		default:
			fmt.Println("Opción inválida. Intente nuevamente.")
		}

		if !continuar {
			fmt.Println("\nEntrada finalizada.")
			return
		}
	}
}
