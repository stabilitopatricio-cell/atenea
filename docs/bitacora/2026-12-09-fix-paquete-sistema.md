# 2026-12-09 — Corrección de deuda técnica del paquete sistema

**Contexto:** Durante la revisión general del 2026-12-08 se identificaron varios
problemas en el paquete `internal/sistema/` que no eran estilísticos: un `panic`
potencial en `MostrarInfoRAM`, una división por cero potencial en `MostrarInfoDiscos`,
un formato roto en la impresión del uso global de CPU, y varios doc comments que
describían funciones inexistentes o comportamiento que el código ya no tenía. Se
decidió abordarlos antes de abrir el bloque Procesos, para no arrastrar la deuda al
siguiente módulo.

--------------------------------------------------------------------------------

## Decisiones

| Decisión | Detalle |
| ------ | ------ |
| **Eliminación de la impresión del uso global de CPU** | `MostrarInfoCPU` imprimía el uso global con `%.1f` sobre `[]float64`, lo que producía un error de formato ilegible. Además, `ObtenerUsoCPU` llama a `cpu.Percent(intervalo, true)` (por núcleo), no devuelve un global. Se elimina la línea del global y se conserva solo el desglose por núcleo. El alcance §2 del módulo se ajusta a "solo por núcleo lógico". |
| **`return` tras "no disponible" en `MostrarInfoRAM`** | Si `ObtenerInfoRAM` falla, se imprime "no disponible", pero accedía a `valor.Total` con `valor == nil`, lo que provocaría un `panic`. Se añade `return` para que la rama de error cierre la función. |
| **Uso de `unidad.UsedPercent` en `MostrarInfoDiscos`** | El código recalculaba el porcentaje a mano (`Used*100/Total`), con riesgo de división por cero si `Total == 0`. gopsutil ya expone `UsedPercent` calculado con protección. Se usa el campo. El porcentaje libre se calcula como `100 - UsedPercent`. |
| **Formato `%.2f` sobre `float64` en `MostrarInfoDiscos`** | El código usaba `%v` sobre división entera, mostrando GB sin decimales. La bitácora del 2026-12-05 decía `%.2f`. Se alinea el código con la bitácora. |
| **Corrección de doc comments** | `ObtenerInfoMemoria`/`MostrarInfoMemoria` → `ObtenerInfoRAM`/`MostrarInfoRAM`. El doc comment de `ObtenerUsoCPU` describía sensores de temperatura, no uso de CPU. `MostrarInfoDiscos` no tenía doc comment. Todo alineado con §6 de convenciones. |
| **Formato de logs de test** | `t.Logf` de `ram_test.go` y `cpu_test.go` usaban formatos que no coincidían con el tipo (división entera, `%.2f` sobre slice). Se corrigen para que el diagnóstico sea legible. |
| **Renormalización de finales de línea** | Tras añadir `.gitattributes` (`*.go text eol=lf`), fue necesario forzar la reescritura de los `.go` del working tree para que `gofmt -l .` sea fiable en Windows. Se borraron los archivos del working tree y se recrearon desde el índice con `git checkout -- .`. Solo cambian finales de línea, no contenido. |

--------------------------------------------------------------------------------

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
| ------ | ------ |
| **Mantener el cálculo manual del porcentaje en Discos** | Añade código sin beneficio; gopsutil ya lo da calculado y protegido contra `Total == 0`. |
| **Eliminar el "Porcentaje libre" de `MostrarInfoDiscos`** | Redundante con "Espacio libre" en GB, pero se conserva porque muestra la información en otra unidad (porcentaje vs. GB), que puede ser útil al usuario. |
| **Corregir solo los `panic` y dejar el resto para más adelante** | La deuda era pequeña y del mismo paquete. Abordarla junta evita otra sesión dedicada. |
| **Renormalizar con `git add --renormalize .` sin recrear los archivos** | No funciona: `--renormalize` actualiza el índice, no el working tree. Los archivos siguen en CRLF hasta que git los recrea. |

--------------------------------------------------------------------------------

## Consecuencias

- **`MostrarInfoRAM` ya no revienta** si `ObtenerInfoRAM` falla. Muestra "no disponible" y termina limpiamente.
- **`MostrarInfoDiscos` ya no puede provocar `panic`** por división por cero. Usa `UsedPercent` de gopsutil.
- **`MostrarInfoCPU` muestra solo el desglose por núcleo.** El uso global se elimina por decisión K2.
- **Los doc comments coinciden con las funciones reales.** §6 de convenciones cumplido.
- **Los logs de test son legibles.**
- **`gofmt -l .` es fiable en Windows** gracias a `.gitattributes` y a la renormalización.
- **El módulo 01 refleja el alcance real:** solo CPU por núcleo, sin global.

--------------------------------------------------------------------------------

## Verificación

| Fecha | Qué | Método | Resultado |
| ------ | ------ | ------ | ------ |
| 2026-12-09 | Compilación y tests | `go test ./...` | `ok github.com/stabilitopatricio-cell/atenea/internal/sistema` |
| 2026-12-09 | Análisis estático | `go vet ./...` | Sin salida |
| 2026-12-09 | Formato | `gofmt -l .` | Sin salida |

--------------------------------------------------------------------------------

> - Documento diseñado por Dédalo.

> - Revisado y validado por Stapaher.