# Ejemplos progresivos de goroutines en Go

Esta carpeta se recorre **antes** que [`channels/`](../channels/README.md).
Primero aprendemos a lanzar trabajo concurrente y a esperarlo correctamente;
solo después aprendemos a comunicarlo.

| Nivel | Ejemplo | Conceptos principales |
|---|---|---|
| 1 | `01_primera_goroutine` | La palabra `go`, la goroutine principal, por qué `time.Sleep` no sirve para sincronizar |
| 2 | `02_varias_goroutines` | Lanzar goroutines en un ciclo, orden no determinista, `runtime.NumGoroutine` |
| 3 | `03_waitgroup` | `sync.WaitGroup`: `Add`, `Done` con `defer`, `Wait` y el paso por puntero |
| 4 | `04_waitgroup_anonimas` | Goroutines anónimas, closures y escritura segura en un slice por índice |
| 5 | `05_condicion_de_carrera` | Condición de carrera, `sync.Mutex`, `sync/atomic` y el detector `-race` |
| 6 | `06_de_waitgroup_a_channel` | Qué resuelve un WaitGroup, qué no, y por qué siguen los channels |

## Cómo ejecutarlos

Desde la raíz del proyecto:

```bash
go run ./goroutines/01_primera_goroutine
go run ./goroutines/02_varias_goroutines
go run ./goroutines/03_waitgroup
go run ./goroutines/04_waitgroup_anonimas
go run ./goroutines/05_condicion_de_carrera
go run ./goroutines/06_de_waitgroup_a_channel
```

El ejemplo 5 está diseñado para fallar. Ejecútalo con el detector de carreras
para ver el reporte con archivo y línea exactos:

```bash
go run -race ./goroutines/05_condicion_de_carrera
```

## Símbolos importantes

```go
go tarea()                 // Ejecuta tarea() en una goroutine nueva.
go func() { ... }()        // Goroutine anónima: se declara y se ejecuta.

var wg sync.WaitGroup      // El valor cero ya está listo para usarse.
wg.Add(1)                  // Registrar una goroutine ANTES de lanzarla.
defer wg.Done()            // Restar uno al contador al terminar.
wg.Wait()                  // Bloquear hasta que el contador llegue a 0.

var mu sync.Mutex          // Candado para proteger memoria compartida.
mu.Lock()                  // Solo una goroutine a la vez puede pasar.
defer mu.Unlock()          // Liberar el candado siempre.
```

## Los cuatro errores más comunes

1. **Terminar `main` sin esperar.** Cuando la goroutine principal termina, el
   programa muere y las demás goroutines se pierden en silencio.
2. **Usar `time.Sleep` para sincronizar.** Adivinar una duración funciona en la
   demo y falla en producción. Usa `WaitGroup` o un channel.
3. **Llamar `wg.Add(1)` dentro de la goroutine.** `main` puede llegar a `Wait()`
   con el contador en cero y no esperar a nadie.
4. **Pasar el `WaitGroup` por valor.** Cada goroutine modificaría su propia
   copia del contador y `Wait()` nunca terminaría.

## Diferencia con los channels

| Pregunta | Herramienta |
|---|---|
| ¿Ya terminaron todas las goroutines? | `sync.WaitGroup` |
| ¿Cómo protejo una variable compartida? | `sync.Mutex` / `sync/atomic` |
| ¿Cómo me entrega cada goroutine su resultado? | `chan` |

> *Don't communicate by sharing memory; share memory by communicating.*
> — Proverbio de Go

Cuando termines esta carpeta continúa con [`channels/`](../channels/README.md).
