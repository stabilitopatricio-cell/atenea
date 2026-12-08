# 2026-12-03 — Depuración y reestructuración de la documentación principal

**Contexto:** Tras la auditoría de READMEs realizada el 2026-12-02, se identificó que el protocolo de colaboración contenía normas técnicas de arquitectura que no le correspondían y que los documentos normativos principales (`00-fundamentos.md`, `01-hoja-de-ruta.md`, `02-convenciones.md` y `03-glosario.md`) presentaban solapamientos e información mutable desincronizada. Se acometió una reestructuración integral para garantizar la **fuente única de verdad** en todo el repositorio.

--------------------------------------------------------------------------------

## Decisiones

| # | Decisión | Detalle |
| ------ | ------ | ------ |
| 1 | **El protocolo de colaboración como meta-documento aislado (`04-protocolo-de-colaboracion.md`)** | Se consolida como un documento paralelo y procedimental de traspaso de contexto entre sesiones exclusivo para Dédalo. No es referenciado por la documentación funcional del proyecto. |
| 2 | **Depuración de `00-fundamentos.md`** | Se eliminan las secciones mutables (hoja de ruta preliminar, árbol estático y resumen de convenciones) para enfocarlo en origen, motivación, roles y acuerdos fundacionales, integrando un mapa de fuentes únicas. |
| 3 | **Actualización y simplificación de `01-hoja-de-ruta.md`** | Se fija como fuente única del estado de módulos (Módulo 0 completado; Módulo 1 en curso por bloques) y se eliminan las listas de conceptos e inventarios de funciones, remitiendo a `docs/modulos/`. |
| 4 | **Consolidación de la Sección 14 en `02-convenciones.md`** | La Sección 14 se establece como la fuente única para la arquitectura de código (contrato de `Mostrar*`, rol de `main`, separación de obtención/presentación y "una función + su test"), eliminando redundancias en la Sección 11. |
| 5 | **Actualización de `03-glosario.md`** | Se incorporan los identificadores implementados en el bloque de CPU (`ObtenerInfoCPU`, `MostrarInfoCPU`, `cpu.go`) para mantener al día el diccionario del proyecto. |

--------------------------------------------------------------------------------

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
| ------ | ------ |
| **Mantener la hoja de ruta preliminar en `00-fundamentos.md`** | Provocaba desincronizaciones continuas entre la propuesta inicial y el estado real del desarrollo en `01-hoja-de-ruta.md`. |
| **Duplicar reglas de arquitectura en la Sección 11 y Sección 14 de convenciones** | La duplicación de normas provoca discrepancias al actualizar; la Sección 14 debe ser la fuente única de verdad. |
| **Incluir inventarios de funciones en `01-hoja-de-ruta.md`** | La hoja de ruta documenta hitos y estado global; el detalle de funciones y alcance vive en el documento de diseño de cada módulo. |

--------------------------------------------------------------------------------

## Consecuencias

* **Los documentos principales quedan depurados:** `00-fundamentos.md`, `01-hoja-de-ruta.md`, `02-convenciones.md` y `03-glosario.md` se mantienen estables y sin redundancias.
* **Fuente única de verdad garantizada:** Cada aspecto del proyecto tiene un único responsable documental asignado.
* **Preparación para el código:** Con la documentación alineada, el proyecto queda listo para retomar la implementación del Bloque de Discos en el Módulo 1.

--------------------------------------------------------------------------------

> - Documento diseñado por Dédalo.

> - Revisado y validado por Stapaher.
