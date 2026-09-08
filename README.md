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
11. **Concurrencia I: Goroutines y WaitGroups** (`go`, `sync.WaitGroup`, `sync.Mutex`, condiciones de carrera)
12. **Concurrencia II: Channels** (búfer, `close`, `select`, worker pools, cancelación)
13. **Algoritmos Avanzados y Estructuras de Datos** (Listas Doblemente Ligadas, Dijkstra)
14. **Ejercicios Prácticos**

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

#### Ruta de concurrencia

La concurrencia está dividida en dos rutas progresivas que se recorren **en
este orden**:

**1. Goroutines y WaitGroups** — cómo lanzar trabajo concurrente y esperarlo.
Guía completa en [`goroutines/README.md`](goroutines/README.md).

```bash
go run ./goroutines/01_primera_goroutine      # go y la goroutine principal
go run ./goroutines/02_varias_goroutines      # ciclos y orden no determinista
go run ./goroutines/03_waitgroup              # Add, Done y Wait
go run ./goroutines/04_waitgroup_anonimas     # goroutines anónimas y closures
go run ./goroutines/05_condicion_de_carrera   # carrera, sync.Mutex y atomic
go run ./goroutines/06_de_waitgroup_a_channel # el puente hacia los channels
```

El ejemplo 5 está diseñado para fallar. Ejecútalo con el detector de carreras
para ver el reporte con archivo y línea exactos:

```bash
go run -race ./goroutines/05_condicion_de_carrera
```

**2. Channels** — cómo comunicar las goroutines entre sí, desde el envío más
básico hasta un pipeline con cancelación. Guía completa en
[`channels/README.md`](channels/README.md).

```bash
go run ./channels/01_basico
go run ./channels/02_buffer
go run ./channels/03_cierre_y_range
go run ./channels/04_select_y_timeout
go run ./channels/05_worker_pool
go run ./channels/06_pipeline_cancelacion
```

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
