# 2026-11-21 — Gestión del CHANGELOG

**Contexto:** Revisión del `CHANGELOG.md` inicial. Se plantea si es redundante con la bitácora, dado que ambas registran cambios del proyecto.

---

## Decisiones

| # | Decisión | Detalle |
|---|---|---|
| 1 | **CHANGELOG y bitácora coexisten** | No son redundantes: registran cosas distintas para destinatarios distintos |
| 2 | **CHANGELOG solo se actualiza al publicar versión o cerrar hito** | No en cada decisión. Evita carga de mantenimiento y solapamiento con la bitácora |
| 3 | **Regla registrada en `02-convenciones.md`, sección 10** | Para que no dependa de la memoria de los autores |
| 4 | **Se eliminan secciones vacías del CHANGELOG** | Keep a Changelog recomienda omitirlas, no rellenarlas con marcadores |

---

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
|---|---|
| **Prescindir del CHANGELOG hasta tener versiones publicadas** | Crear el hábito desde ahora es más barato que introducirlo cuando el proyecto ya rueda |
| **CHANGELOG por cada decisión** | Duplicaría la bitácora; carga sin beneficio para el usuario |
| **Fusionar CHANGELOG y bitácora** | Destinatarios distintos (usuario vs. desarrollador); unidades distintas (versión vs. fecha); granularidad distinta |
| **Registrar la regla solo en el propio CHANGELOG** | El sitio natural de las reglas es convenciones; el CHANGELOG es un documento operativo, no normativo |

---

## Consecuencias

- El CHANGELOG crecerá solo en hitos (versiones o módulos cerrados), no por cada cambio.
- La bitácora sigue siendo el registro completo del proceso de desarrollo.
- La regla queda escrita en `02-convenciones.md`, sección 10, para consulta futura.
- La sección `[No publicado]` del CHANGELOG refleja el estado listo para publicar, no el trabajo en curso.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.