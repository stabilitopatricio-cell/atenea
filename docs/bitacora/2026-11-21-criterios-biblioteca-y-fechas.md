# 2026-11-21 — Criterios de Biblioteca y unificación de fechas

**Contexto:** Segunda sesión de trabajo documental. Se consolidan criterios de estructuración de la Biblioteca, se unifica el formato de fecha y se formalizan reglas de mantenimiento documental. Las decisiones de esta sesión gobiernan cómo crece la documentación a partir de ahora.

---

## Decisiones

| # | Decisión | Detalle |
|---|---|---|
| 1 | **Formato de fecha único: ISO 8601** | Se elimina el enfoque dual. `AAAA-MM-DD` en todo: contenido de documentos, nombres de archivo y código. Razón: el ecosistema (Git, sistemas de archivos, herramientas) está configurado para ISO; mantener dos formatos generaba fricción permanente a cambio de una legibilidad marginal |
| 2 | **Criterios de estructuración de la Biblioteca** | Documentados en `biblioteca/README.md`. Resumen: un directorio por tema con entidad propia; agrupación diferida; README obligatorio en todo directorio |
| 3 | **Umbral de agrupación diferida: 3 o más** | Cuando existan tres o más recursos de la misma naturaleza, se valorará crear una carpeta común. Antes de ese umbral, cada recurso vive en la raíz |
| 4 | **`gopsutil` y `api-win32` permanecen en la raíz** | Se rechaza agruparlos en `dependencias/` de forma preventiva. Se agruparán cuando el criterio del punto 3 se cumpla |
| 5 | **README por carpeta con estructura fija** | Función de la carpeta + qué debe contener + qué NO debe contener + índice si procede. Extensión: 3-6 líneas de prosa además del índice. Aplicado a `biblioteca/go/`, `biblioteca/git/`, `docs/`, `cmd/` |
| 6 | **`conceptos-fundamentales.md` ubicado en `biblioteca/go/`** | Coherencia con la estructura de la Biblioteca: el contenido sobre el lenguaje Go vive en su carpeta temática |
| 7 | **Estados de la tabla de Biblioteca: `Disponible` / `Pendiente`** | Se descarta `Hecho`, que contradecía la instrucción del propio README |
| 8 | **Automatización de sincronización README ↔ carpeta: aparcada** | Se reconoce como idea válida, pero prematura. Se registrará como posible proyecto de aprendizaje futuro cuando se domine Go |
| 9 | **Principio operativo de convenciones** | Los formatos convenidos se aceptan automáticamente salvo indicación contraria razonada. Toda excepción se evalúa contra la convención misma: si la excepción es sólida, se reevalúa la convención |

---

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
|---|---|
| **Mantener enfoque dual de fechas** (`DD-MM-AAAA` en docs, ISO en código) | Fricción permanente en un ecosistema configurado para ISO; el coste de adaptación es único, el de mantener dos formatos es continuo |
| **`biblioteca/dependencias/` con `gopsutil/` y `api-win32/`** | Sobreestructura preventiva: crea carpetas vacías para un problema que aún no existe |
| **`biblioteca/otros/` como cajón temporal** | Sin criterio definido; difumina las categorías existentes; los cajones "otros" crecen sin control |
| **`cmd/README.md` innecesario** (postura inicial de Dédalo) | Reevaluada: cada nivel documenta su propio ámbito. `cmd/` explica la categoría; `cmd/atenea/` explica la pieza concreta |
| **Automatizar la sincronización de READMEs ahora** | El ahorro real es mínimo en la fase actual; un script solo resolvería la tabla, no la parte útil del README (función, qué no va aquí); sería scope creep sobre Atenea |
| **READMEs extensos** | Se limitan a 3-6 líneas de prosa. Si crecen, se convierten en mantenimiento y empiezan a mentir con el tiempo |

---

## Consecuencias

- **La Biblioteca tiene ahora un criterio explícito de crecimiento**, no dependiente de la memoria de los autores. Dentro de meses, la pregunta "¿creo una carpeta nueva?" se responde consultando el README, no recordando esta conversación.
- **Toda fecha en el proyecto es ISO 8601**, sin excepciones. La comprobación con `Select-String` confirmó cero apariciones del formato antiguo.
- **Los READMEs por carpeta requieren mantenimiento manual** al añadir o mover archivos. Es un coste aceptado y conocido.
- **El principio operativo de convenciones** (punto 9) se aplicará en adelante: las convenciones se respetan por defecto; las excepciones se argumentan y, si procede, modifican la convención.
- **El Módulo 0 queda pendiente solo de su commit de cierre.** Toda la documentación fundacional, de estructura y de criterios está completa.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.