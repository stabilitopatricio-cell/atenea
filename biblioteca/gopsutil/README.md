# biblioteca/gopsutil/

Documentación oficial de `gopsutil`, la biblioteca de terceros para obtener información del sistema.

**Función:** centralizar la referencia de la API de `gopsutil` que usa Atenea, verificada
contra la documentación oficial.

**Qué debe haber aquí:** enlaces a la documentación oficial y las funciones concretas
que el proyecto utiliza, con su firma verificada.

**Qué NO va aquí:** documentación de la biblioteca estándar de Go (esa vive en `go/`)
ni notas sobre versiones anteriores de la biblioteca.

## Datos verificados

| Campo | Valor |
|---|---|
| Módulo | `github.com/shirou/gopsutil/v4` |
| Versión mayor actual | v4 (última verificada: v4.26.10, 2026-11-21) |
| Documentación oficial | https://pkg.go.dev/github.com/shirou/gopsutil/v4 |

## Funciones usadas en el Módulo 1

Firmas verificadas contra la documentación oficial el 2026-11-21.

| Subpaquete | Función | Firma | Uso en Atenea |
|---|---|---|---|
| `cpu` | `Percent` | `func Percent(interval time.Duration, percpu bool) ([]float64, error)` | Uso de CPU |
| `cpu` | `Counts` | `func Counts(logical bool) (int, error)` | Número de núcleos |
| `mem` | `VirtualMemory` | `func VirtualMemory() (*VirtualMemoryStat, error)` | Uso de memoria RAM |
| `disk` | `Partitions` | `func Partitions(all bool) ([]PartitionStat, error)` | Listado de discos |
| `process` | `Processes` | `func Processes() ([]*Process, error)` | Listado de procesos |

Las firmas de los tipos devueltos (`VirtualMemoryStat`, `PartitionStat`, `Process`)
se consultarán en la documentación oficial cuando se implemente cada función.

## Advertencia sobre documentación antigua

El historial de cambios v2→v3 contiene referencias a funciones que ya no existen o han cambiado de nombre en v4 (por ejemplo, `GetDiskSerialNumber()`→ `SerialNumber()`, `GetLabel()` → `Label()`). **No debe usarse como referencia.** La fuente de verdad es la documentación oficial enlazada arriba.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.