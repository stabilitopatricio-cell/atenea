# gopsutil — Referencia - API

| Campo | Valor |
|---|---|
| **Fuente** | [gopsutil](https://pkg.go.dev/github.com/shirou/gopsutil/v4/cpu) |
| **Versión de referencia** | v4.26.10 (última verificada: 2026-11-21) |
| **Última revisión** | 2026-11-30 |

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

El historial de cambios v2→v3 contiene referencias a funciones que ya no existen o han cambiado de nombre en v4 (por ejemplo, `GetDiskSerialNumber()`→ `SerialNumber()`, `GetLabel()` → `Label()`). **No debe usarse como referencia.** La fuente de verdad es la documentación oficial enlazada en el README de la carpeta.