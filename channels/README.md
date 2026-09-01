# Ejemplos progresivos de channels en Go

Los ejemplos están ordenados desde el concepto más sencillo hasta patrones de
concurrencia más completos. Cada carpeta contiene un programa independiente.

| Nivel | Ejemplo | Conceptos principales |
|---|---|---|
| 1 | `01_basico` | Crear, enviar y recibir por un channel sin búfer |
| 2 | `02_buffer` | Channels con búfer, `len` y `cap` |
| 3 | `03_cierre_y_range` | Cerrar un channel y consumirlo con `range` |
| 4 | `04_select_y_timeout` | Esperar varios eventos con `select` y limitar la espera |
| 5 | `05_worker_pool` | Varios workers, distribución de tareas y `WaitGroup` |
| 6 | `06_pipeline_cancelacion` | Pipeline, channels direccionales y cancelación segura |

## Cómo ejecutarlos

Desde la raíz del proyecto:

```bash
go run ./channels/01_basico
go run ./channels/02_buffer
go run ./channels/03_cierre_y_range
go run ./channels/04_select_y_timeout
go run ./channels/05_worker_pool
go run ./channels/06_pipeline_cancelacion
```

## Símbolos importantes

```go
canal := make(chan string) // Channel que envía y recibe strings.
canal <- valor             // Enviar un valor.
valor := <-canal           // Recibir un valor.
salida chan<- string       // Channel de solo envío.
entrada <-chan string      // Channel de solo recepción.
close(canal)               // Avisar que no se enviarán más valores.
```

El cierre normalmente debe hacerlo la goroutine productora. Un channel no se
cierra para liberar memoria; se cierra para comunicar que no habrá más datos.
