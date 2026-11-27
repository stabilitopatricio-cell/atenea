# Atenea — Hoja de ruta

> Plan de módulos y criterios para darlos por cerrados.
> Este documento se actualiza a medida que avanza el proyecto.

| Campo | Valor |
|---|---|
| **Última revisión** | 2026-11-18 |

---

## Principios generales

1. **Un módulo a la vez.** No se abre un módulo nuevo sin cerrar el anterior.
2. **Criterio de cierre de un módulo** — se considera cerrado cuando:

   - Su documento en `docs/modulos/` está completo (objetivo, alcance, no-alcance, dependencias).
   - El código compila sin errores ni advertencias relevantes.
   - **`go test ./...` pasa sin fallos** (pruebas automatizadas en verde).
   - **La prueba manual está documentada** en la sección "Verificación" del documento del módulo.
   - El módulo, el `CHANGELOG.md` y el glosario están actualizados.

3. **Sin código completo de regalo.** La implementación se construye función a función,
   comprendiendo la sintaxis y el porqué de cada decisión.

---

## Módulo 0 — Base del proyecto

**Objetivo:** dejar el proyecto listo para construir, con el entorno funcionando y las
convenciones fijadas.

**Entregables:**

| Nº | Tarea | Estado |
|---|---|---|
| 0.1 | Instalar Go y verificar versión con `go version` | Pendiente |
| 0.2 | Instalar/Configurar editor (VS Code + extensión Go, u otro) | Pendiente |
| 0.3 | Crear el repositorio local y el `go.mod` con `go mod init` | Pendiente |
| 0.4 | Instalar, configurar e inicializar repositorio Git | Pendiente |
| 0.5 | Crear la estructura de carpetas de código (`cmd/`, `internal/`) | Pendiente |
| 0.6 | Redactar `docs/02-convenciones.md` y `docs/glosario.md` | Pendiente |
| 0.7 | Traducir y documentar la documentación Oficial fundamental en `biblioteca/` | Pendiente |

**Conceptos fundamentales de Go que documentarán:** estructura de un programa (`package`, `import`, `func main`), `go run`, `go build`, el `go.mod` y los módulos, `gofmt`.

**Criterio de cierre:** Todos los **'Pendiente'** realizados y comprobados

---

## Módulo 1 — Información del sistema

**Objetivo:** mostrar por consola información de recursos del sistema: uso de CPU, memoria RAM,
espacio en disco y procesos en ejecución. **Solo lectura.**

**Alcance (lo que sí hace):**
- Obtener y mostrar uso de CPU.
- Obtener y mostrar uso de memoria.
- Obtener y mostrar espacio libre/ocupado por disco.
- Listar procesos en ejecución (PID y nombre).

**No-alcance (lo que NO hace, por ahora):**
- No modifica nada del sistema.
- No mata procesos (eso será el Módulo 3).
- No tiene interfaz gráfica.
- No guarda histórico ni logs persistentes.
- No distingue qué procesos son del sistema y cuáles del usuario.

**Dependencias previstas:**
- Biblioteca `gopsutil` (documentación a registrar en `biblioteca/gopsutil/`).
- Biblioteca estándar: `fmt`, `os`, `sort` (previsiblemente).

**Conceptos de Go que se verán:**
- Importación de paquetes externos y `go get`.
- Funciones con parámetros y valor de retorno.
- Manejo de errores (`err != nil`, `if`, `return`).
- Estructuras (`struct`) y campos.
- Bucles (`for`, `range`) y condicionales.
- Formateo de salida con `fmt` (`Printf`, `Sprintf`).
- **Pruebas automatizadas:** `testing`, `*testing.T`, `t.Error`, `t.Fatalf`, `t.Run`, `go test ./...`, table-driven tests.
- **Separación obtención / presentación** de funciones (diseño testeable).

**Criterio de cierre:** ejecutar el programa en Windows y obtener por consola los cuatro bloques de información, con valores que coincidan (dentro de un margen razonable) con los del Administrador de tareas de Windows.

**Riesgos previstos:**
- Diferencias entre versiones de Windows en la información devuelta.
- Permisos: ciertos datos de procesos pueden requerir privilegios.
- `gopsutil` puede haber cambiado su API entre versiones: **verificar contra la
  documentación oficial registrada en `biblioteca/` antes de escribir código.**

---

## Módulos futuros (resumen)

| Nº | Módulo | Objetivo | Depende de |
|---|---|---|---|
| 2 | Limpieza de temporales | Identificar y borrar archivos temporales con confirmación | Módulo 0 |
| 3 | Gestión de procesos | Listar y finalizar procesos | Módulo 1 |
| 4 | Registro de Windows | Consultar claves del registro | Módulo 0, 3 |

El detalle de cada uno se escribirá en su momento, al abrir el módulo.

---

## Registro de cambios de este documento

| Fecha | Cambio |
|---|---|
| 2026-11-18 | Creación. Detalle de Módulo 0 y Módulo 1; resumen de módulos 2-4. |
| 2026-11-21 | Concretado el criterio de cierre con `go test ./...` y prueba manual documentada. Añadidos conceptos de testing a los que se verán en el Módulo 1. |

---

## NOTA

Este documento es una versión preliminar y como tal es susceptible a modificaciones y precisiones adicionales.

---

>- Documento diseñado por Dédalo. 

>- Revisado y validado por Stapaher.