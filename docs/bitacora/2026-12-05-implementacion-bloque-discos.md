# 2026-12-05 — Implementación del bloque de Discos

**Contexto:**  Implementación y verificación del bloque de Discos en `internal/sistema/disco.go` y `internal/sistema/disco_test.go` correspondiente al Módulo 1. Se incluye la consulta de espacio en disco (total, usado, libre y porcentaje) por partición montada y la presentación formateada en consola en Gigabytes (GB).

--------------------------------------------------------------------------------

## Decisiones

| Decisión | Detalle |
| ------ | ------ |
| **Descubrimiento de unidades con `disk.Partitions(false)`** | Se utiliza `disk.Partitions(false)` para listar las particiones físicas y activas del sistema, omitiendo pseudo-sistemas de archivos o unidades virtuales no montadas. |
| **Uso directo de `disk.UsageStat` de gopsutil** | Se utiliza la estructura original de la librería que ya expone `Path`, `Fstype`, `Total`, `Used`, `Free` y `UsedPercent` |
| **Tolerancia a fallos parciales con `continue`** | Si `disk.Usage(p.Mountpoint)` falla en una unidad concreta (ej. lectores de CD/DVD vacíos o unidades extraíbles no preparadas), se omite esa partición con `continue` y se prosigue con las demás (§14.1). |
| **Firma y comportamiento de `MostrarInfoDiscos`** | Siguiendo la Sección 14.3, `MostrarInfoDiscos` no devuelve error. Si la obtención falla, muestra un mensaje informativo en consola. Formatea los bytes a Gigabytes (`%.2f GB`). |

--------------------------------------------------------------------------------

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
| ------ | ------ |
| **Crear un struct personalizado `InfoDisco`** | `disk.UsageStat` contiene todos los campos requeridos para la presentación en la consola del Módulo 1. |

--------------------------------------------------------------------------------

## Consecuencias

*   **`discos.go` implementado:**  Funciones `ObtenerInfoDiscos()` y `MostrarInfoDiscos()` operativas.
*   **`discos_test.go` implementado:**  Pruebas automatizadas en verde (`PASS`) validando particiones, capacidad total y porcentajes.
*   **Integración en `main.go`:**  Bloque de Discos integrado y comprobado funcionalmente en el orquestador principal.

--------------------------------------------------------------------------------

> - Documento diseñado por Dédalo.

> - Revisado y validado por Stapaher.
