package main

import (
	"fmt"
	"gotutorial/hospital"
)

func main() {
	// 1. Declaración de variables tradicional
	doc := hospital.NuevoMedico(
		"Dr. House",
		"Diagnóstico",
		"Mañana",
	)

	// Podemos acceder a los atributos públicos
	fmt.Println("Médico:", doc.Nombre)
	fmt.Println("Especialidad:", doc.Especialidad)
	fmt.Println("-------------------------")

	// --- 2. DICCIONARIOS (MAPS) ---
	// Ideales para Tablas de Símbolos en compiladores (Ej: Variable -> Valor)
	tablaSimbolos := make(map[string]int)

	tablaSimbolos["edad"] = 25
	tablaSimbolos["peso"] = 70

	fmt.Println("Valor de 'edad':", tablaSimbolos["edad"])

	// Comprobar si una llave existe en el diccionario:
	valor, existe := tablaSimbolos["altura"]
	if !existe {
		fmt.Println("La variable 'altura' no ha sido declarada en el mapa.")
	} else {
		fmt.Println("Valor de 'altura':", valor)
	}
	fmt.Println("-------------------------")

	// --- 3. SWITCH CASE ---
	// En Go, el switch no necesita 'break' manual al final de cada caso.
	token := "IF"

	switch token {
	case "IF", "ELSE": // Se pueden agrupar casos separados por comas
		fmt.Println("El token es una estructura de control")
	case "VAR":
		fmt.Println("El token es una declaración de variable")
	default:
		fmt.Println("Token desconocido")
	}
	naoko := &Mangaka{
		Nombre: "Naoko Takeuchi",
		Pais:   "Japón",
	}

	hiromu := &Mangaka{
		Nombre: "Hiromu Arakawa",
		Pais:   "Japón",
	}

	obra1 := naoko.CrearObra("Sailor Moon", "Fantasía", 60)
	obra2 := hiromu.CrearObra("Fullmetal Alchemist", "Aventura", 116)
	obra3 := hiromu.CrearObra("Silver Spoon", "Comedia", 131)

	fmt.Println(obra1.Resumen())
	fmt.Println(obra2.Resumen())
	fmt.Println(obra3.Resumen())

	fmt.Printf(
		"%s tiene %d obras registradas\n",
		hiromu.Nombre,
		len(hiromu.Obras),
	)

	fmt.Printf(
		"Total de capítulos: %d\n",
		hiromu.TotalCapitulos(),
	)
}
