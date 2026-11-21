# 2026-11-20 — Estructuración inicial del proyecto

**Contexto:** Fase fundacional de Atenea. Se define el lenguaje, el nombre, la licencia,
la estructura de repositorio, la documentación y los acuerdos de colaboración antes de
escribir la primera línea de código funcional.

---

## Decisiones

| # | Decisión | Detalle |
|---|---|---|
| 1 | **Lenguaje: Go** | Frente a Python, por menor número de caminos posibles, rendimiento, ejecutables estáticos y acceso a APIs nativas de Windows |
| 2 | **Nombre del proyecto: Atenea** | Forma estándar en español (no "Athenea") |
| 3 | **Colaborador: Dédalo** | Modelo LLM; coautor documental y guía técnico. Sin acrónimos |
| 4 | **Licencia: MIT** | Permisiva; maximiza adopción y reutilización |
| 5 | **Estructura de código: `cmd/` + `internal/`** | Convención del ecosistema Go; separa punto de entrada de lógica |
| 6 | **Estructura documental** | `docs/` con documentos numerados, `bitacora/`, `modulos/`, `glosario.md` |
| 7 | **Idioma** | Documentación íntegra en español; identificadores en español sin tildes ni ñ. Transición futura al inglés con el glosario como mapa |
| 8 | **Fechas:** | ISO 8601 (`AAAA-MM-DD`)
| 9 | **Biblioteca unificada** | Sin subcarpeta `go/`; `conceptos-fundamentales.md` con enlaces directos a fuentes oficiales y bibliografía consolidada al final |
| 10 | **READMEs por carpeta** | Cada carpeta documenta su función y qué debe/no debe contener (3-6 líneas) |
| 11 | **Git simplificado temporalmente** | Sin commits incrementales durante el Módulo 0; un commit limpio al cierre del módulo. La práctica se retoma con el código |
| 12 | **Acuerdos de colaboración** | Sin jerarquía; contra-argumentación con fundamento; verificación contra fuentes oficiales; un bloque a la vez |

---

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
|---|---|
| **Python como lenguaje** | Exceso de opciones y librerías equivalentes; genera parálisis y bucles de reimplementación (causa del bloqueo motivacional) |
| **"Athenea" con h** | No es la forma estándar en español del nombre griego |
| **Licencias GPL / Apache 2.0** | GPL limita el uso en productos cerrados; Apache 2.0 es válida pero MIT es más simple y suficiente para este proyecto |
| **Estructura `aplicacion/`** | No es convención Go; mezcla el `main` con la lógica; no escala a múltiples ejecutables |
| **Identificadores en inglés desde el inicio** | Carga cognitiva excesiva en fase de aprendizaje; se pospone con transición planificada |
| **Separar `fuentes-oficiales.md` de `conceptos-fundamentales.md`** | Duplicación innecesaria; los enlaces directos en cada concepto cumplen la misma función |
| **Bitácora con una entrada por tema** | Fragmentación excesiva; toda esta fase es un mismo acto fundacional |

---

## Consecuencias

- **El Módulo 0 queda documentalmente cerrado**: fundacional, hoja de ruta, convenciones, glosario, biblioteca y READMEs.
- **El primer commit limpio se hará al cierre del Módulo 0**, agrupando toda la estructura inicial.
- **La transición al inglés** requerirá mantener el glosario actualizado desde el primer identificador.
- **Los READMEs requieren mantenimiento manual** al añadir o mover archivos. Se valoró automatizarlo; se pospone como proyecto de aprendizaje futuro.
- **La regla "un bloque a la vez"** queda operativa: no se abre el Módulo 1 hasta cerrar el 0.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.