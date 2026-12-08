# Go — Conceptos fundamentales

> Notas propias sobre los conceptos básicos de Go necesarios para el Módulo 0.
> No es traducción de la documentación oficial: son explicaciones con nuestras palabras.
> Las fuentes oficiales se citan al final de cada sección y se consolidan en la Bibliografía.
> Última revisión: 2026-12-08

---

## 1. `package`

**Qué es:** la primera línea no vacía de todo archivo `.go`. Declara a qué **paquete**
pertenece el archivo. Un paquete es la unidad de organización del código en Go.

**Regla:** todos los archivos `.go` de un mismo directorio deben declarar el **mismo**
`package`. No se pueden mezclar paquetes en un mismo directorio.

**Ejemplo:**

```go
package main
```

**Convenciones:**

- El nombre del paquete se escribe en **minúsculas**, sin guiones ni guiones bajos.
  Se prefiere una sola palabra: `sistema`, no `sistema_utils` ni `sistema-utils`.
- El paquete llamado `main` es especial: indica que ese archivo pertenece a un
  **programa ejecutable**, no a una biblioteca reutilizable.

**Dos tipos de paquete:**

| Tipo | Nombre del paquete | Produce |
|---|---|---|
| Ejecutable | `main` | Un binario (`.exe` en Windows) |
| Biblioteca | cualquier otro (`sistema`, `limpieza`...) | Código importable por otros paquetes |

> **Fuente:** [1], [2]

---

## 2. `import`

**Qué es:** la declaración que indica qué paquetes (externos o internos) necesita
un archivo para compilar. Va justo después de `package`.

**Ejemplo simple:**

```go
import "fmt"
```

**Ejemplo con varios paquetes:**

```go
import (
    "fmt"
    "os"
    "strings"
)
```

**Convenciones:**

- Los imports se agrupan: primero la biblioteca estándar, después las dependencias
  externas y, por último, los paquetes internos del proyecto. Cada grupo separado
  por una línea en blanco.
- Un import que no se usa en el archivo **impide la compilación**. Go es estricto en
  esto: no permite imports "por si acaso".
- Los editores (con `gopls`) añaden y eliminan imports automáticamente al guardar.

**Ejemplo con agrupación:**

```go
import (
    "fmt"
    "os"

    "github.com/shirou/gopsutil/v4/cpu"

    "github.com/stabilitopatricio-cell/atenea/internal/sistema"
)
```

> **Fuente:** [1], [2]

---

## 3. `func main`

**Qué es:** la **función de entrada** del programa. Cuando ejecutas un binario Go,
el sistema operativo llama a `main.main` y el programa arranca ahí.

**Reglas:**

- Debe existir **una y solo una** función `main` en el paquete `main`.
- No recibe parámetros y no devuelve valores.
- Su firma exacta es `func main() { ... }`. Cualquier otra cosa no es la función de entrada.

**Ejemplo mínimo:**

```go
package main

import "fmt"

func main() {
    fmt.Println("Atenea arrancando")
}
```

**Qué NO va en `main`:**

- Lógica de negocio extensa. `main` debe ser **corto**: arrancar, invocar los módulos,
  terminar. La lógica vive en `internal/`.
- Definiciones de tipos o funciones auxiliares de un módulo concreto. Esas van en su paquete.

> **Fuente:** [1], [2]

---

## 4. `go run`

**Qué es:** un comando que **compila y ejecuta** un programa Go en un solo paso, sin
dejar el binario en disco.

**Ejemplo:**

```
go run ./cmd/atenea
```

**Cuándo usarlo:** durante el desarrollo, para probar cambios rápidamente.

**Ventaja:** no genera archivos `.exe` que luego haya que borrar.
**Inconveniente:** cada ejecución recompila; en proyectos grandes es lento (en Atenea, no).

> **Fuente:** [3]

---

## 5. `go build`

**Qué es:** un comando que **compila** el programa y deja el **binario ejecutable** en disco.

**Ejemplo:**

```
go build -o atenea.exe ./cmd/atenea
```

El `-o atenea.exe` indica el nombre del archivo de salida. Sin `-o`, Go nombra el
ejecutable según el último elemento de la ruta (en este caso, `atenea.exe`).

**Cuándo usarlo:** para distribuir el programa (dar el `.exe` a alguien) o para
probar el binario real sin la capa de `go run`.

**Ventaja:** produce un ejecutable independiente, que no necesita Go instalado para funcionar.
**Inconveniente:** genera un archivo que hay que gestionar (por eso lo excluimos del repositorio
en `.gitignore`).

> **Fuente:** [3]

---

## 6. `go.mod` y los módulos

**Qué es un módulo:** la unidad de organización y versionado de código en Go. Agrupa
uno o varios paquetes bajo un nombre común y una versión.

**Qué es `go.mod`:** el **manifiesto** del módulo. Un archivo de texto en la raíz del
proyecto que declara:

- **`module`**: el nombre (ruta) del módulo.
- **`go`**: la versión de Go con la que se escribió.
- **`require`**: las dependencias externas (aparecerán cuando usemos `go get`).

**Ejemplo del `go.mod` de Atenea:**

```
module github.com/stabilitopatricio-cell/atenea

go 1.27.4
```

**Archivo hermano: `go.sum`**

Cuando el proyecto tenga dependencias externas, aparecerá un archivo `go.sum` junto
al `go.mod`. Contiene las **sumas de verificación** (hashes) de cada dependencia
descargada. Garantiza que nadie las ha manipulado. **No se edita a mano.**

**Comandos relacionados:**

| Comando | Qué hace |
|---|---|
| `go mod init <nombre>` | Crea el `go.mod` |
| `go get <paquete>` | Descarga una dependencia y la añade al `go.mod` |
| `go mod tidy` | Sincroniza `go.mod`/`go.sum` con el código (añade lo que falta, elimina lo que sobra) |

> **Fuente:** [4]

---

## 7. `gofmt`

**Qué es:** la **herramienta oficial de formato** de Go. Reindenta, alinea y normaliza
el código según el estilo canónico del lenguaje.

**Por qué existe:** para acabar con los debates de estilo (tabuladores vs espacios,
dónde poner las llaves, etc.). En Go, el estilo lo decide `gofmt`, no el programador.

**Cómo se usa:**

- **Automático (recomendado):** VS Code lo aplica al guardar, si tienes activada la
  opción `editor.formatOnSave`. No tienes que ejecutarlo a mano.
- **Manual, sobre un archivo:**
  ```
  gofmt -w archivo.go
  ```
  El `-w` significa "write" (escribir los cambios en el archivo).
- **Manual, sobre todo el proyecto:**
  ```
  gofmt -w .
  ```

**Regla del proyecto:** todo el código debe pasar por `gofmt` antes de un commit. VS
Code lo aplica al guardar (`editor.formatOnSave`). Para que la verificación independiente
con `gofmt -l` sea fiable en Windows, el repositorio incluye un `.gitattributes` que
fuerza LF en los archivos `.go`.

> **Fuente:** [5]

---

## Bibliografía (Go Docs)

Fuentes oficiales citadas en este documento. **Verificar los enlaces antes de dar la
bibliografía por buena** (regla del proyecto: la fuente oficial prevalece sobre la memoria).

| Nº | Recurso | URL |
|---|---|---|
| [1] | Tour de Go | https://go.dev/tour/ |
| [2] | Especificación del lenguaje Go | https://go.dev/ref/spec |
| [3] | Documentación del comando `go` | https://go.dev/cmd/go/ |
| [4] | Guía de módulos de Go | https://go.dev/doc/modules/ |
| [5] | Documentación de `gofmt` | https://pkg.go.dev/cmd/gofmt |

---

## Registro de cambios de este documento

| Fecha | Cambio |
|---|---|
| 2026-11-20 | Creación inicial. Siete conceptos fundamentales del Módulo 0. |
| 2026-12-08 | Aclaración en §7 sobre `.gitattributes` para que la verificación con `gofmt -l` sea fiable en Windows. |

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher. 

NOTA: Pendiente de enlazar  las definiciones directamente a la fuente oficial.