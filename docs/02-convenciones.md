# Atenea — Convenciones
Reglas de estilo, arquitectura y organización del proyecto. Normativo: si algo aquí escrito no se cumple, se corrige o se cambia aquí primero.

| Campo | Valor |
| ------ | ------ |
| **Última revisión** | 2026-12-08 |

--------------------------------------------------------------------------------

## 1. Idioma

| Ámbito | Idioma | Notas |
| ------ | ------ | ------ |
| Documentación | Español | Íntegra, con tildes y ñ |
| Identificadores de código (fase inicial) | Español | Sin tildes, sin ñ, sin caracteres especiales |
| Identificadores de código (transición futura) | Inglés | Se hará de forma progresiva, con el glosario como mapa |
| Sintaxis de Go (`func`, `package`, `range`, ...) | Inglés | Inevitable: lo define el lenguaje |
| APIs de la biblioteca estándar y de terceros (`fmt.Println`, ...) | Inglés | Inevitable: lo define el ecosistema |
| Texto visible al usuario (mensajes, salidas) | Español | Con tildes y ñ, con normalidad |

**Términos técnicos ya asentados en el ecosistema** (por ejemplo, buffer, handler, wrapper) se mantendrán en inglés cuando traducirlos produzca rodeos innecesarios. Se registrarán en el glosario si son traducidos.

--------------------------------------------------------------------------------

## 2. Nombres de archivos y carpetas

* Minúsculas exclusivamente.
* Sin tildes, sin ñ, sin diéresis, sin caracteres especiales.
* Sin espacios.
* Separador: guion medio (`-`) para documentos y carpetas; guion bajo (`_`) para archivos `.go` cuando sea necesario (preferir una sola palabra siempre que sea posible).
* Ejemplos válidos: `informacion_sistema.go`, `bitacora/`, `00-fundamentos.md`, `archivo.md`.
* Ejemplos inválidos: `información.go`, `Sistema.go`, `mi archivo.go`.

--------------------------------------------------------------------------------

## 3. Identificadores en Go

Se siguen las convenciones del lenguaje Go, aunque el contenido sea español:

| Tipo de identificador | Convención | Ejemplo |
| ------ | ------ | ------ |
| Exportado (visible fuera del paquete) | PascalCase | `ObtenerInfoCPU`, `ListarProcesos` |
| No exportado (privado del paquete) | camelCase | `obtenerInfoCPU`, `listarProcesos` |
| Constantes | PascalCase (exportadas) o camelCase (privadas) | `VersionActual`, `maxIntentos` |
| Acrónimos | Mayúsculas consistentes | `ID`, `CPU`, `RAM` (no `Id`, `Cpu`) |

Los identificadores **no llevarán tildes ni ñ**: `informacion`, no `información`; `depuracion`, no `depuración`.
Cada identificador nuevo se registrará en `docs/03-glosario.md` con su traducción al inglés prevista.

### Abreviaturas en identificadores

Se aceptan:
* **Universales del ecosistema Go:** `err`, `ctx`, `i`, `n` (contadores), `r`/`w` (reader/writer), `f` (file), `s` (string).
* **De dominio universalmente entendidas:** `cpu`, `ram`, `pid`, `id`, `url`, `http`, `api`.
* **Receptores de una o dos letras:** `p` en `func (p *Proceso) ...` (idiomático en Go por ser la inicial del tipo).

Se rechazan:
* **Abreviaturas crípticas o específicas del codebase:** `p.g`, `p.exe`, `p.pf`.
* **Encadenamiento de abreviaturas:** `p.g.metodo()`.

**Regla práctica:** Si alguien ajeno al proyecto necesita abrir el archivo para entender qué significa una abreviatura, no es aceptable. El código debe leerse, no descifrarse.

--------------------------------------------------------------------------------

## 4. Formato del código

* **`gofmt` es obligatorio.** VS Code lo aplica al guardar (`editor.formatOnSave`). Para que la verificación con `gofmt -l` sea fiable en Windows, el repositorio incluye un `.gitattributes` que fuerza LF en los archivos `.go` (ver raíz del repositorio).
* **Tabuladores**, no espacios. Es la convención de Go y `gofmt` los aplica por defecto.
* **Longitud de línea:** La que determine `gofmt`. No se impone un límite arbitrario.
* **Llaves:** Siempre en la misma línea de la declaración (exigencia del compilador de Go).

--------------------------------------------------------------------------------

## 5. Estructura de un archivo `.go`

Orden recomendado:
1. `package`
2. `import` (agrupados: biblioteca estándar, dependencias externas, paquetes internos del proyecto, separados por línea en blanco)
3. Constantes
4. Variables de paquete
5. Tipos (`struct`, `interface`)
6. Funciones (exportadas primero, no exportadas después)

--------------------------------------------------------------------------------

## 6. Comentarios en código

* **Funciones y tipos exportados:** Comentario de documentación (doc comment) empezando por el nombre del identificador. Ejemplo: `// ObtenerInfoCPU devuelve el uso actual de CPU.`
* **Lógica no obvia:** Comentario de línea explicando el **porqué**, no el qué.
* **Idioma:** Español.

--------------------------------------------------------------------------------

## 7. Mensajes de commit (Conventional Commits)

Formato: `tipo: descripción breve en minúsculas`

| Tipo | Cuándo se usa |
| ------ | ------ |
| `feat` | Nueva funcionalidad |
| `fix` | Corrección de error |
| `docs` | Cambios solo en documentación |
| `chore` | Tareas de mantenimiento (dependencias, configuración) |
| `refactor` | Reescritura sin cambio de comportamiento |
| `test` | Añadir o modificar pruebas |
| `style` | Cambios de formato sin cambio de lógica |
| `perf` | Mejora de rendimiento |

--------------------------------------------------------------------------------

## 8. Ramas

* `main` es la rama principal y siempre debe estar estable.
* Para trabajo en curso, ramas descriptivas: `feat/modulo-sistema`, `fix/calculo-memoria`, `docs/glosario-bloque-discos`.
* **`main` está protegida en GitHub:** todo cambio pasa por Pull Request, sin excepciones, incluidos los administradores. El push directo está bloqueado por regla de repositorio.
* Se permite trabajar directamente sobre una rama de trabajo personal sin PR intermedio; el PR se abre al final, cuando la unidad de trabajo está completa. Pero `main` solo recibe cambios vía PR.

--------------------------------------------------------------------------------

## 9. Fechas

| Contexto | Formato | Ejemplo |
| ------ | ------ | ------ |
| Código (logs, nombres de archivo generados) | ISO 8601: AAAA-MM-DD | 2026-11-19 |

--------------------------------------------------------------------------------

## 10. Versionado

Se sigue **versionado semántico** (`MAYOR.MENOR.PARCHE`):
* **MAYOR**: Cambios incompatibles con versiones anteriores.
* **MENOR**: Nueva funcionalidad compatible.
* **PARCHE**: Correcciones compatibles.

Durante la fase de desarrollo inicial, el proyecto permanecerá en `0.x.y`.

### Cuándo se actualiza el CHANGELOG

El `CHANGELOG.md` recibe entradas **solo al publicar una versión** (tag `vX.Y.Z`) o al cerrar un hito significativo (como un módulo completo).

| Documento | Registra | Destinatario | Cuándo |
| ------ | ------ | ------ | ------ |
| `CHANGELOG` | Qué cambió (resultado) | Usuario de Atenea | Al publicar versión o cerrar módulo |
| Bitácora | Por qué se decidió (proceso) | Desarrollador de Atenea | Al tomar cada decisión |

La sección `[No publicado]` refleja solo lo que está cerrado y listo para publicarse.

--------------------------------------------------------------------------------

## 11. Pruebas

Las pruebas automatizadas forman parte del método de trabajo desde el Módulo 1. Una función de obtención de datos no se da por terminada sin su prueba (ver [14.4](#144-regla-de-oro-de-la-implementación)).

### 11.1 Estructura de archivos de prueba

* **Un archivo de test por archivo de código**, en el mismo directorio: `ram.go` → `ram_test.go`.
* **Mismo paquete que el código** (`package sistema`), para tests unitarios directos.
* **Nomenclatura:** `func TestXxx(t *testing.T)`, donde `Xxx` es el nombre de la función o del comportamiento probado.

### 11.2 Enfoque de pruebas

| Enfoque | Cuándo usarlo |
| ------ | ------ |
| **Test simple** (`func TestXxx(t *testing.T)`) | Un solo caso, sin variaciones |
| **Table-driven** | Varios casos de entrada/salida para la misma función |

En table-driven, cada caso se ejecuta como un **subtest** con `t.Run(nombre, func(t *testing.T) {...})`.

### 11.3 Alcance según arquitectura

La separación entre la obtención de datos y su presentación por consola rige la cobertura de pruebas (ver §14.3). Las funciones que obtienen datos tienen test unitario obligatorio; las funciones de presentación se verifican mediante ejecución manual.

### 11.4 Momentos de ejecución

* **Durante el desarrollo:** `go test ./...` tras implementar o modificar una función.
* **Antes de cerrar un módulo:** `go test ./...` en verde es criterio de cierre obligatorio.

### 11.5 Cobertura

La cobertura es un **indicador**, no un objetivo arbitrario. Se busca cubrir los caminos con lógica real (éxito, error, casos límite).

### 11.6 Alcance inicial

Aplica desde el Módulo 1 en adelante (el Módulo 0 carecía de código funcional).

--------------------------------------------------------------------------------

## 12. Documentación

* Todo en Markdown.
* Un documento por módulo en `docs/modulos/`.
* Decisiones relevantes en `docs/bitacora/`.
* `CHANGELOG.md` actualizado en cada versión/módulo cerrado.
* `biblioteca/` como fuente de verdad técnica de librerías.

### Momento de la documentación

| Documento | Cuándo se escribe | Por qué |
| ------ | ------ | ------ |
| **Diseño del módulo** (`docs/modulos/`) | **Antes** de implementar | Es el plano: evita improvisar y sirve de checklist |
| **Bitácora** (`docs/bitacora/`) | **Después**, de inmediato | Registra decisiones reales y alternativas descartadas |
| **Verificación** (sección del módulo) | **Después** de probar | Registra resultados reales comprobados |
| **Glosario** | **Continuo** | Al crear cada identificador nuevo |
| **CHANGELOG** | **Al cerrar hito** | Al publicar versión o cerrar módulo |

---

## 13. README de carpeta

> Cada carpeta del repositorio documenta su propia razón de existir.

### 13.1 Regla general

Toda carpeta del repositorio incluye un archivo `README.md` que declara:

- **Objeto de existencia:** qué debe contener la carpeta y qué **no** debe contener.
  Toda carpeta existe por un motivo concreto y bien definido, incluso si ese motivo
  es puramente organizacional (agrupar subcarpetas). El motivo se declara siempre,
  para evitar reestructuraciones infundadas por olvido del propósito original.
- **Protocolo:** cómo se nombran los archivos y qué estructura interna siguen,
  cuando aplique. Cuando no exista protocolo, se declara
  como "no aplica" de forma explícita, para distinguir "no hay protocolo" de
  "se olvidó documentarlo".

### 13.2 Objeto de existencia

Se describe en términos de **tipo de archivo**, no de archivos concretos.

| Válido | Inválido |
|---|---|
| "Aquí viven las funciones que obtienen y muestran información del sistema, un archivo por recurso" | "Aquí están `ram.go` y `cpu.go`" |

Debe declarar también qué **no** debe contener la carpeta (en medida de lo posible), para evitar que se
llene de lo que no le corresponde. Ejemplo: "aquí no va código de presentación
ni configuración del ejecutable".

### 13.3 Protocolo

Cuando la carpeta tenga reglas propias de nombrado o estructura interna (por
ejemplo, un archivo de test por archivo de código), se declaran aquí.

Las reglas que ya estén fijadas en este documento se **referencian** por sección,
no se copian. Una norma copiada en dos sitios es una norma que se puede
desincronizar.

### 13.4 Contenido prohibido

El README de carpeta **no** incluye:

| Elemento prohibido | Motivo | Dónde consultarlo |
|---|---|---|
| **Inventario de archivos actuales** | Al añadir o quitar un archivo, el inventario miente | `tree` o `git` |
| **Estado de la carpeta** ("completa", "en progreso") | Es estado mutable y ya tiene dueño | `01-hoja-de-ruta.md` (módulos) y bitácora (decisiones) |
| **Copia de normas ya fijadas en este documento** | Duplicación que se desincroniza | La sección correspondiente de `02-convenciones.md` |

La distinción que lo resuelve: **objeto y protocolo son estables** (definen la
carpeta, cambian poco); **inventario y estado son mutables** (cambian con cada
archivo, tienen fuente única en otro sitio). El README documenta lo estable.

### 13.5 Nombre

El archivo se llama `README.md`, en mayúsculas, sin prefijo numérico ni sufijo.
Es el nombre estándar que GitHub y la mayoría de herramientas reconocen y muestran
al abrir la carpeta.

### 13.6 Relación con el resto de la documentación

El README de carpeta es documentación **local y estable**: describe qué es la
carpeta, no qué contiene ahora ni en qué estado está. La información mutable
(estado, inventario, verificación) tiene su propia fuente única y no se duplica
aquí.

---

## 14. Arquitectura del código

Fuente única de verdad de la estructura del código en Go.

### 14.1 Contrato de las funciones `Mostrar*`

Ninguna función `Mostrar*` devuelve error. Si el getter falla, muestra "no disponible" y continúa con el resto. `main` es orquestador y no gestiona errores de presentación.

### 14.2 Rol de `main`

`main` **coordina**, no presenta. Llama a las funciones de presentación del paquete `internal/` y termina.

### 14.3 Separación obtención / presentación

Las funciones que **obtienen datos** (`ObtenerInfoX`) devuelven un valor y un error, no escriben en consola y requieren test automatizado. Las funciones que **muestran por consola** (`MostrarInfoX`) formatean y escriben, no devuelven error y se verifican manualmente.

### 14.4 Regla de oro de la implementación

**Una función + su test.** No se da una función de obtención de datos por terminada sin su prueba automatizada en verde. Excepción documentada: las funciones `Mostrar*` (presentación) se verifican manualmente.

---

## Registro de cambios de este documento

| Fecha | Cambio |
| ------ | ------ |
| 2026-11-19 | Creación inicial. |
| 2026-11-21 | Adición del apartado de **Abreviaturas en identificadores**, en la sección 3. |
| 2026-11-21 | Adición de la sección 11 "Pruebas" y renumeración de la sección "Documentación" de 11 -> 12. |
| 2026-11-27 | Adición de protocolo procedimental respecto al Momento de la Documentación, integrado en la sección 12. |
| 2026-11-29 | Adición de la sección 13 - README de carpeta |
| 2026-12-03 | Adición de las sección 14 - Arquitectura del código. |
| 2026-12-03 | Depuración documental: consolidación de la Sección 14 como fuente única de arquitectura y eliminación de explicaciones duplicadas en la Sección 11. |
| 2026-12-08 | Corrección de erratas varias y ejemplos en Sección 2. |
| 2026-12-08 | Aclaración en §4 sobre `.gitattributes` para que la verificación con `gofmt -l` sea fiable en Windows. |
| 2026-12-08 | Corrección de la Sección 8: `main` está protegida en GitHub y todo cambio pasa por PR. Se aclara el uso de ramas de trabajo personales. |

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.