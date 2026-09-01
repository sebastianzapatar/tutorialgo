# 🐹 Go (Golang) Masterclass - Universidad EIA

¡Bienvenido al repositorio oficial del **Tutorial Intensivo de Go (4 Horas)**! Este proyecto está diseñado especialmente para los estudiantes de la materia de Compiladores e introduce todos los conceptos clave de Go desde cero.

## 🚀 Contenido del Tutorial

El curso está condensado en una **página web interactiva e institucional** que cubre los siguientes temas:

1. **Introducción a Go** (Qué es y por qué usarlo)
2. **Ventajas, Desventajas y Mayores Logros**
3. **Instalación y Configuración Inicial**
4. **Go Modules y Gestión de Paquetes**
5. **Tipos de Datos y Arreglos** (Primitivos, Arrays estáticos, Slices, Vector Mixto `any`)
6. **Sintaxis Básica y Estructuras de Control** (Ciclos `for`, `switch-case`, `maps`)
7. **Entrada y Salida (I/O)** (Lectura de consola y archivos)
8. **Funciones y Punteros**
9. **Programación Funcional en Go** (Closures, Higher-Order Functions)
10. **Structs y Métodos**
11. **Concurrencia: Goroutines y Channels**
12. **Algoritmos Avanzados y Estructuras de Datos** (Listas Doblemente Ligadas, Dijkstra)
13. **Ejercicios Prácticos**

## 🖥️ Cómo usar este repositorio

### 1. Ver la Presentación (El Tutorial)
Todo el material teórico y práctico está en un solo lugar. Simplemente haz doble clic o arrastra el archivo `index.html` a tu navegador web favorito (Chrome, Firefox, Safari, Edge).

El contenido local funciona sin instalación. Para ver las fuentes, las imágenes y el resaltado de sintaxis se necesita conexión a internet, ya que esos recursos se cargan desde servicios externos.

### 2. Ejecutar el código de prueba
En la raíz del proyecto encontrarás el archivo `main.go`. Para ejecutarlo, abre tu terminal en esta carpeta y corre el siguiente comando:

```bash
go run .
```

Este comando descargará cualquier dependencia si existiese y ejecutará tu código al instante.

Los ejemplos de concurrencia también se pueden ejecutar por separado:

```bash
go run ./channels/basico
go run ./channels/editorial
```

También hay una ruta de seis ejemplos de channels, ordenados desde el envío más
básico hasta un pipeline con cancelación. Consulta la guía en
[`channels/README.md`](channels/README.md).

El ejemplo sencillo de programación orientada a objetos con chefs y platos se
puede ejecutar sin goroutines ni channels:

```bash
go run ./poo/chefs
```

### 3. Gestionar Paquetes Propios
Este tutorial incluye ejemplos de creación de paquetes internos (módulos). En la carpeta `hospital/` encontrarás el archivo `medico.go`. 
Para importarlo en tu `main.go`, el módulo ha sido inicializado bajo el nombre `gotutorial`.

## 🛠️ Tecnologías Utilizadas

- **HTML5, CSS3 y Vanilla JavaScript:** Para la presentación interactiva (scroll espía, copiar código, Glassmorphism).
- **Highlight.js:** Para el coloreado de sintaxis de los bloques de código Go.
- **Go 1.22+:** Lenguaje base enseñado en este repositorio.

---
*Desarrollado para la clase de Compiladores de la Universidad EIA.*
