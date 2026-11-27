# 2026-11-21 — Adopción de pruebas automatizadas

**Contexto:** Tras implementar la primera función del Módulo 1 (`MostrarInfoMemoria`),
se plantea incorporar pruebas automatizadas desde el inicio en lugar de dejarlas para
fases avanzadas. La propuesta inicial del autor es "una función + un test".

---

## Decisiones

| # | Decisión | Detalle |
|---|---|---|
| 1 | **Tests desde el Módulo 1, no al final** | Se adopta la disciplina "función + test" desde la primera funcionalidad. Se acepta el coste de avanzar más lento a cambio de mayor robustez |
| 2 | **Un archivo de test por archivo de código** | `memoria.go` → `memoria_test.go`, mismo directorio, mismo paquete |
| 3 | **Separar obtención de datos de presentación** | Las funciones que obtienen datos devuelven un valor (testeable); las que formatean salida se verifican manualmente |
| 4 | **Cobertura como indicador, no como objetivo** | Se cubren los caminos con lógica real (éxito, error, límites), no se persigue un porcentaje |
| 5 | **`go test ./...` antes de cerrar un módulo** | Se añade al criterio de cierre: sin tests en verde, el módulo no se cierra |

---

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
|---|---|
| **Tests solo al final del módulo** | Los errores se acumulan; depurar 200 líneas cuesta más que 15 |
| **Tests solo en módulos críticos** | El Módulo 1 es el más simple del proyecto. Si aquí se omite, no habrá criterio para incluirlo en los demás |
| **"Una función de código = una función de test"** | En Go, la unidad de test es el **comportamiento**, no la función. Una función con varios caminos necesita varios tests |
| **Testear `MostrarInfoMemoria` capturando la salida de `stdout`** | Engorroso y frágil. El problema es de diseño: si no se puede testear sin trucos, separar en dos funciones es mejor solución |
| **Esperar a tener interfaz gráfica o API para testear** | Los tests no dependen de la interfaz. Se testea la lógica, no la presentación |

---

## Consecuencias

- **La función `MostrarInfoMemoria` se refactoriza** en `ObtenerInfoMemoria` (testeable)
  y `MostrarInfoMemoria` (presentación). Se aplicará el mismo patrón a las funciones
  de CPU, discos y procesos.
- **Nuevo archivo `memoria_test.go`** en `internal/sistema/`.
- **Nuevo comando en el flujo de trabajo:** `go test ./...` antes de cerrar un módulo.
- **Documentación actualizada:** sección 11 de `02-convenciones.md`, criterio de cierre
  en `01-hoja-de-ruta.md`, y línea en `00-fundamentos.md`.
- **El Módulo 0 queda excluido:** no tuvo código funcional. La regla aplica desde el Módulo 1.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.