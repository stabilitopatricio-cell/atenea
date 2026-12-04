# Atenea

Suite modular de mantenimiento y optimización para Windows, escrita en Go.

> **Estado:** fase de desarrollo inicial. Los módulos se construyen uno a uno y se
> cierran antes de abrir el siguiente.

---

## Sobre este proyecto

Atenea es un **proyecto de formación autodidacta** en programación. Se desarrolla a
tiempo parcial, compaginado con un empleo a tiempo completo y una familia, por lo que
el ritmo de avance es deliberadamente pausado: primero se comprende, después se implementa.

El objetivo no es competir con herramientas consolidadas, sino aprender construyendo
algo real, útil y comprensible de principio a fin.

**Se aceptan comentarios y sugerencias constructivas.** Si algo se puede mejorar
—código, documentación, diseño—, se agradece la observación.

---

## Módulos

| Nº | Módulo | Estado |
|---|---|---|
| 0 | Base del proyecto: entorno, estructura y documentación | ✅ Completado |
| 1 | Información del sistema: CPU y RAM | 🔄 En desarrollo (CPU y RAM completados; discos y procesos pendientes) |
| 2 | Limpieza de archivos temporales | ⏳ Pendiente |
| 3 | Gestión de procesos | ⏳ Pendiente |
| 4 | Consulta del registro de Windows | ⏳ Pendiente |

El detalle de cada módulo vive en [`docs/modulos/`](docs/modulos/).

---

## Requisitos

- **Go 1.27 o superior.** Verificar con `go version`.
- **Windows** (x86-64). El proyecto está diseñado para Windows; no se garantiza su
  funcionamiento en otros sistemas.

---

## Cómo ejecutar

Desde la raíz del proyecto:

`go run ./cmd/atenea`

Si es la primera ejecución, Go descargará las dependencias declaradas en `go.mod`.

---

## Cómo ejecutar los tests

`go test ./...`

Para ver el detalle de cada test:

`go test -v ./...`

**Nota:** el test de temperatura puede mostrar `SKIP` en equipos cuyo WMI no expone
sensores. Es un resultado válido: documenta una limitación de la plataforma, no un fallo.

---

## Documentación

- [Documento fundacional](docs/00-fundamentos.md) — origen, propósito y reglas del proyecto
- [Hoja de ruta](docs/01-hoja-de-ruta.md) — plan de módulos y criterios de cierre
- [Convenciones](docs/02-convenciones.md) — reglas de estilo y organización
- [Glosario](docs/03-glosario.md) — diccionario de identificadores y términos
- [Bitácora](docs/bitacora/) — registro fechado de decisiones
- [Biblioteca](biblioteca/) — fuentes oficiales de referencia

---

## Autores

- **Stapaher** — Fundador y desarrollador principal.
- **Dédalo** — Colaborador y guía técnico (modelo LLM). Coautor documental.

---

## Licencia

MIT. Véase [LICENSE](LICENSE).
