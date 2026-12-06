# Atenea — Glosario

Diccionario de identificadores y términos del proyecto. Documento **vivo**: crece con el código.

**Utilidad doble:** sirve de referencia para la futura transición de identificadores al inglés y facilita la lectura del código a colaboradores angloparlantes.

| Campo | Valor |
| ------ | ------ |
| **Última revisión** | 2026-12-05 |

---

## 1. Identificadores propios (español ↔ inglés)

Tabla de equivalencias entre el identificador en español (utilizado en la fase inicial) y su traducción proyectada al inglés.

| Español (actual) | Inglés (futuro) | Paquete / archivo | Notas |
| ------ | ------ | ------ | ------ |
| `ObtenerInfoRAM` | `GetRAMInfo` | `internal/sistema/ram.go` | Obtiene el estado de memoria RAM vía gopsutil |
| `MostrarInfoRAM` | `ShowRAMInfo` | `internal/sistema/ram.go` | Formatea y muestra por consola la información de RAM |
| `ram.go` | `ram.go` | `internal/sistema/` | Archivo de funciones relacionadas con RAM |
| `ObtenerInfoCPU` | `GetCPUInfo` | `internal/sistema/cpu.go` | Obtiene el uso global de CPU vía gopsutil |
| `MostrarInfoCPU` | `ShowCPUInfo` | `internal/sistema/cpu.go` | Formatea y muestra por consola la información de CPU |
| `cpu.go` | `cpu.go` | `internal/sistema/` | Archivo de funciones relacionadas con CPU |
| `ObtenerInfoDiscos` | `GetDiskInfo` | `internal/sistema/discos.go` | Obtiene la información de uso de espacio de las particiones activas vía gopsutil |
| `MostrarInfoDiscos` | `ShowDiskInfo` | `internal/sistema/discos.go` | Formatea y muestra por consola la información de uso de espacio de discos |
| `discos.go` | `disks.go` | `internal/sistema/` | Archivo de funciones relacionadas con discos y almacenamiento |

---

## 2. Términos técnicos del ecosistema Go

| Término | Definición breve |
| ------ | ------ |
| `package` | Declaración que indica a qué paquete pertenece un archivo. Todo archivo `.go` pertenece a uno. |
| `import` | Declaración de paquetes externos o internos que un archivo necesita. |
| `func main` | Función de entrada del ejecutable. Obligatoria en el paquete `main`. |
| `go run` | Compila y ejecuta un programa Go sin dejar binario en disco. |
| `go build` | Compila el programa y genera un ejecutable en disco. |
| `go.mod` | Manifiesto del módulo: nombre, versión de Go y dependencias. |
| `gofmt` | Herramienta oficial de formato de código Go (formato obligatorio). |
| `gopls` | Servidor de lenguaje de Go; motor de autocompletado en el editor. |
| `struct` | Tipo compuesto que agrupa campos con nombre (registro). |
| `interface` | Tipo que define un conjunto de métodos que otro tipo debe implementar. |

---

## 3. Términos del proyecto

| Término | Definición |
| ------ | ------ |
| **Módulo** (de Atenea) | Cada una de las funcionalidades independientes que componen la suite. Se numeran (`Módulo 0`, `Módulo 1`, etc.) y se cierran antes de abrir el siguiente. |
| **Paquete** (Go) | Unidad de organización del código. Un directorio con archivos `.go` del mismo `package`. |
| **Biblioteca** | Directorio `biblioteca/` con la documentación oficial de referencia. Fuente única de verdad técnica. |

---

## Registro de cambios de este documento

| Fecha | Cambio |
| ------ | ------ |
| 2026-11-19 | Creación inicial con estructura y primeros términos. |
| 2026-11-22 | Adición de los identificadores del bloque RAM (`ObtenerInfoRAM`, `MostrarInfoRAM`, `ram.go`). |
| 2026-12-03 | Adición de los identificadores del bloque CPU (`ObtenerInfoCPU`, `MostrarInfoCPU`, `cpu.go`) y actualización de la revisión general. |
| 2026-12-05 | Adición de los identificadores del bloque Discos (`ObtenerInfoDiscos`, `MostrarInfoDiscos`, `discos.go`). |

---

> - Documento diseñado por Dédalo.

> - Revisado y validado por Stapaher.
