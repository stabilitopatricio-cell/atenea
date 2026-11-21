# Atenea — Convenciones

> Reglas de estilo y organización del proyecto. Normativo: si algo aquí escrito no se cumple, se corrige o se cambia aquí primero.

| Campo | Valor |
|---|---|
| **Última revisión** | 2026-11-19 |

---

## 1. Idioma

| Ámbito | Idioma | Notas |
|---|---|---|
| Documentación | Español | Integra, con tildes y ñ |
| Identificadores de código (fase inicial) | Español | Sin tildes, sin ñ, sin caracteres especiales |
| Identificadores de código (transición futura) | Inglés | Se hará de forma progresiva, con el glosario como mapa |
| Sintaxis de Go (`func`, `package`, `range`, ...) | Inglés | Inevitable: lo define el lenguaje |
| APIs de la biblioteca estándar y de terceros (`fmt.Println`, ...) | Inglés | Inevitable: lo define el ecosistema |
| Texto visible al usuario (mensajes, salidas) | Español | Con tildes y ñ, con normalidad |

**Términos técnicos ya asentados en el ecosistema** (por ejemplo, `buffer`, `handler`, `wrapper`) se mantendrán en inglés cuando traducirlos produzca rodeos innecesarios. Se registrarán en el glosario si son traducidos.

---

## 2. Nombres de archivos y carpetas

- Minúsculas exclusivamente.
- Sin tildes, sin ñ, sin diéresis, sin caracteres especiales.
- Sin espacios.
- Separador: guion medio (`-`) para documentos y carpetas; guion bajo (`_`) para archivos `.go` cuando sea necesario (aunque se preferirá una sola palabra siempre que sea posible).
- Ejemplos válidos: `informacion_sistema.go`, `bitacora/`, `00-fundamentos.md`, `glosario.md`.
- Ejemplos inválidos: `información.go`, `Sistema.go`, `mi archivo.go`.

---

## 3. Identificadores en Go

Se siguen las convenciones del lenguaje Go, aunque el contenido sea español:

| Tipo de identificador | Convención | Ejemplo |
|---|---|---|
| Exportado (visible fuera del paquete) | `PascalCase` | `ObtenerInfoCPU`, `ListarProcesos` |
| No exportado (privado del paquete) | `camelCase` | `obtenerInfoCPU`, `listarProcesos` |
| Constantes | `PascalCase` (exportadas) o `camelCase` (privadas) | `VersionActual`, `maxIntentos` |
| Acrónimos | Mayúsculas consistentes | `ID`, `CPU`, `RAM` (no `Id`, `Cpu`) |

Los identificadores **no llevarán tildes ni ñ**: `informacion`, no `información`; `depuracion`, no `depuración`.

Cada identificador nuevo se registrará en `docs/glosario.md` con su traducción al inglés prevista.

---

## 4. Formato del código

- **`gofmt` es obligatorio.** VS Code lo aplica al guardar (`editor.formatOnSave`).
- **Tabuladores**, no espacios. Es la convención de Go y `gofmt` los aplica por defecto. La anchura visual la decide el editor.
- **Longitud de línea:** la que determine `gofmt`. No se impone un límite arbitrario.
- **Llaves:** siempre en la misma línea de la declaración. No es solo estilo: es una obligación del compilador de Go (por la inserción automática de punto y coma). El estilo C/Java (llave en línea aparte) no compila.

---

## 5. Estructura de un archivo `.go`

Orden recomendado:

1. `package`
2. `import` (agrupados: biblioteca estándar, dependencias externas, paquetes internos del proyecto, separados por línea en blanco)
3. Constantes
4. Variables de paquete
5. Tipos (`struct`, `interface`)
6. Funciones (exportadas primero, no exportadas después)

---

## 6. Comentarios en código

- **Funciones y tipos exportados:** comentario de documentación (doc comment) empezando por el nombre del identificador. Ejemplo: `// ObtenerInfoCPU devuelve el uso actual de CPU.`
- **Lógica no obvia:** comentario de línea explicando el **porqué**, no el qué.
- **Idioma:** español (coherente con la documentación).

---

## 7. Mensajes de commit (Conventional Commits)

Formato: `tipo: descripción breve en minúsculas`

| Tipo | Cuándo se usa |
|---|---|
| `feat` | Nueva funcionalidad |
| `fix` | Corrección de error |
| `docs` | Cambios solo en documentación |
| `chore` | Tareas de mantenimiento (dependencias, configuración) |
| `refactor` | Reescritura sin cambio de comportamiento |
| `test` | Añadir o modificar pruebas |
| `style` | Cambios de formato sin cambio de lógica |
| `perf` | Mejora de rendimiento |

Ejemplos válidos: `feat: añadir modulo de informacion del sistema`, `docs: actualizar hoja de ruta`, `fix: corregir calculo de memoria libre`.

---

## 8. Ramas

- `main` es la rama principal y siempre debe estar estable.
- Para trabajo en curso, ramas descriptivas: `feat/modulo-sistema`, `fix/calculo-memoria`.
- Mientras el proyecto esté en una sola mano y en fase de aprendizaje, se permite trabajar directamente sobre `main` si el cambio es pequeño. Para cambios grandes o experimentales, se recomienda rama.

---

## 9. Fechas

| Contexto | Formato | Ejemplo |
|---|---|---|
| Código (logs, nombres de archivo generados) | ISO 8601: `AAAA-MM-DD` | `2026-11-19` |


---

## 10. Versionado

Se sigue **versionado semántico** (`MAYOR.MENOR.PARCHE`):

- **MAYOR**: cambios incompatibles con versiones anteriores.
- **MENOR**: nueva funcionalidad compatible.
- **PARCHE**: correcciones compatibles.

Durante la fase de desarrollo inicial, el proyecto permanecerá en `0.x.y`.

---

## 11. Documentación

- Todo en Markdown.
- Un documento por módulo en `docs/modulos/`.
- Decisiones relevantes en `docs/bitacora/`.
- `CHANGELOG.md` actualizado en cada versión.
- La Biblioteca (`biblioteca/`) es la fuente de verdad técnica.

---

## Registro de cambios de este documento

| Fecha | Cambio |
|---|---|
| 2026-11-19 | Creación inicial. |

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.