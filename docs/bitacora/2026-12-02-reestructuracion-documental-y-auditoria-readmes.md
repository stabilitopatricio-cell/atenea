# 2026-12-02 — Reestructuración documental y auditoría de READMEs

**Contexto:** Tras la publicación del repositorio, la revisión de la documentación
reveló inconsistencias entre lo que los documentos decían y lo que el código hacía:
estados desactualizados, inventarios de archivos que ya no coincidían, referencias a
documentos inexistentes. Se decidió acometer una auditoría completa de los READMEs
y fijar una norma que evitara que las inconsistencias se repitieran. La auditoría
reveló, a su vez, que el protocolo de colaboración contiene reglas técnicas que no
le corresponden y que varios documentos normativos se solapan.

---

## Decisiones

| # | Decisión | Detalle |
|---|---|---|
| 1 | **Nueva sección 13 en convenciones: README de carpeta** | Toda carpeta declara objeto de existencia (qué contiene y qué no, en términos de tipo) y protocolo (nombrado y estructura interna). Sin inventario de archivos, sin estado, sin copia de normas. El README documenta lo estable; lo mutable vive donde tiene su fuente única |
| 2 | **Protocolo "No aplica" explícito** | Cuando una carpeta no tiene reglas propias de estructuración, se declara "No aplica" en lugar de omitir la sección. Distingue "no hay protocolo" de "se olvidó documentarlo" |
| 3 | **Cabecera de versión en el archivo de contenido, no en el README** | La fuente, la versión de referencia y la última revisión se declaran en la cabecera del archivo de documentación, no en el README de la carpeta. Motivo: si hay varios archivos de contenido, la cabecera en el README se duplicaría o quedaría huérfana. El README se mantiene estable; la versión viaja con el contenido |
| 4 | **Modelo README + archivo de contenido** | El README declara objeto y protocolo; el contenido mutable (enlaces, referencias de API) vive en archivos aparte dentro de la misma carpeta. Ejemplos: `biblioteca/git/enlaces-oficiales.md`, `biblioteca/gopsutil/referencia-api.md` |
| 5 | **Auditoría de los 11 READMEs del repositorio** | Diez auditados y corregidos conforme a Sección 13 de convenciones; uno creado (`internal/sistema/README.md`, que no existía e incumplía la Sección 13.1). Resultado: todos cumplen las Secciones 13.1–13.4 |
| 6 | **Regla "3 archivos" para crear carpetas en `docs/`** | Se crea una carpeta cuando exista al menos 3 archivos que contener. Excepción registrada: `modulos/`, con un documento y tres módulos previstos a corto plazo. La excepción es una decisión fechada (esta entrada), no una regla permanente |
| 7 | **El protocolo de colaboración no será referenciado por la documentación** | El protocolo es un documento de traspaso entre sesiones, de uso exclusivo de Dédalo. La documentación (READMEs, docs de módulo) no lo referencia; el protocolo referencia a la documentación, nunca al revés. |

---

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
|---|---|
| **Cabecera de versión en el README de la carpeta** | Con varios archivos de contenido en la misma carpeta, la cabecera se duplica o queda huérfana. La versión describe el contenido, y el contenido vive en los archivos |
| **Versión en el nombre de la carpeta** (`gopsutil-v4.26.10/`) | Rompe referencias de otros documentos y enlaces relativos, complica el historial de Git y no aplica a fuentes sin versión fija (Git, Markdown). El nombre identifica el tema; la versión es un atributo |
| **Índice dentro de `docs/README.md`** | Un índice es inventario mutable: se desincroniza. Si se necesita navegación, se crea `indice.md` aparte, que no se considera documentación normativa |
| **Registrar la excepción de `modulos/` en el README de `docs/`** | La regla "3 archivos" es permanente; la excepción es una decisión fechada. Las decisiones van a bitácora, no al README |
---

## Consecuencias

- **Los once READMEs del repositorio cumplen la Sección 13.** El estándar queda fijado en convenciones y aplicado.
- **La documentación deja de duplicar estado e inventario.** El estado vive en `01-hoja-de-ruta.md`; las decisiones, en bitácora; los archivos existentes, en `tree` o `git`.
- **El README raíz mantiene su excepción implícita** como presentación pública del proyecto. No se documenta porque no necesita explicación.
---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.