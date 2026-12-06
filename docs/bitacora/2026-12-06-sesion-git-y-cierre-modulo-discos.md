# 2026-12-06 — Gestión de ramas y resolución de conflictos

**Contexto:** Cierre del bloque de Discos del Módulo 1. El código estaba implementado y verificado, y la documentación alineada en local, pero el trabajo llevaba varias sesiones sin commitear. El objetivo era publicarlo en `main` sin perder nada y sin arrastrar deuda documental. Durante el proceso aparecieron conflictos con `origin/main` que revelaron un problema de fondo en la gestión de ramas.

--------------------------------------------------------------------------------

## Decisiones

| Decisión | Detalle |
| ------ | ------ |
| **Abandono del patrón de ramas de larga vida** | Se descarta mantener `docs-reestructuracion` como rama permanente para futuras reestructuraciones documentales. Se adopta el patrón de §8 de `02-convenciones.md`: una rama por unidad de trabajo (`feat/modulo-*`, `docs/*`), cerrada y borrada al mergear. La comodidad de "no abrir y cerrar ramas" no compensa el riesgo de acumulación y desincronización. |
| **Resolución de conflictos en local, no en el editor de GitHub** | Ante conflictos en un PR, se resuelven en local (`git merge origin/main` en la rama, resolución manual, push normal) en lugar de usar los botones "Accept current" / "Accept incoming" de GitHub. Motivo: el editor de GitHub oculta el contexto entre marcadores y un "Accept" a ciegas puede descartar trabajo silenciosamente en `main` protegida. |
| **Conflicto `rename/delete` del glosario resuelto con `--ours`** | `docs/glosario.md` fue renombrado a `docs/03-glosario.md` en `origin/main` y borrado en la rama. Se resuelve quedándose con la versión de la rama (`git checkout --ours`), que ya tenía el contenido correcto en `03-glosario.md`. No se crea un `glosario.md` duplicado. |
| **Sección 13 de `02-convenciones.md`: se conserva la versión extendida** | El merge dejó duplicada la sección "13. README de carpeta": una compacta (de la rama) y una extendida (de `origin/main`). Se conserva la extendida (13.1 a 13.6), se elimina la compacta y se reordena para que la sección 13 quede antes de la 14. Decisión de contenido, no de git. |
| **Commits separados por naturaleza** | El trabajo de la sesión se divide en commits según tipo: `docs:` para correcciones documentales, `feat:` para el bloque de Discos. El stash de `cpu/ram/ram_test` se trata en su propia rama y su propio commit, con su propia bitácora. Un mensaje de commit debe poder describir con verdad todo lo que contiene. |
| **El stash de cpu/ram no se mezcla con el bloque Discos** | Los cambios en `internal/sistema/cpu.go`, `ram.go` y `ram_test.go` se aíslan con `git stash` y se tratan en sesión aparte. Contienen tres naturalezas distintas: un cambio funcional (bucle por núcleo en `cpu.go`), una nota personal en el código (`ram.go`) y un `tLogf` diagnóstico (`ram_test.go`). Ninguna pertenece al bloque Discos. |

--------------------------------------------------------------------------------

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
| ------ | ------ |
| **Rebase + `push --force` de `docs-reestructuracion` sobre `origin/main`** | Reescribe historia en una rama ya publicada. Para una rama personal es viable, pero el merge normal logra el mismo resultado sin force-push. Se prefiere el camino conservador. |
| **`-X ours` global en el merge** | Aunque resolvió la mayoría de conflictos, dejó la sección 13 duplicada porque los bloques no se solapaban línea a línea. Un merge automático no sustituye una revisión de contenido. |
| **Squash del PR en GitHub** | Aplana toda la rama en un commit sobre `main`. Pierde la granularidad del historial (`e416df0`, `4b5c496`, `ed41d60`, `2326ff5`) y dificulta rastrear decisiones. Se prefiere "Merge pull request". |
| **Commit único con código y documentación juntos** | Rompe §7 (un tipo por commit). Un mensaje `feat:` con correcciones documentales ajenas, o un `docs:` con código, miente sobre su contenido. |
| **Mantener `docs-reestructuracion` abierta como rama permanente** | Acumula deuda: al cerrar la sesión estaba 2 commits por delante de `main` sin fusionar, y ya contenía un `feat:` (discos) dentro de una rama llamada "docs". El nombre dejó de describir el contenido. |

--------------------------------------------------------------------------------

## Consecuencias

* **`main` en `8d72035`** — merge del PR #6 (bloque Discos).
* **PR #5** (`docs-reestructuracion`) y **PR #6** (`feat/modulo-discos`) mergeados y cerrados.
* **Ramas `docs-reestructuracion` y `feat/modulo-discos`** borradas en local y en remoto.
* **Módulo 1** con RAM, CPU y Discos completados, testeados y verificados.
* **Pendiente:** stash `wip: refactor cpu/ram pendiente` (`stash@{0}`), que se tratará en rama propia (`feat/refactor-cpu-ram` o similar) con verificación y bitácora. Incluye el cambio funcional de CPU por núcleo, que requiere fila nueva en la tabla de Verificación del módulo.
* **Pendiente:** bloque Procesos del Módulo 1.

--------------------------------------------------------------------------------

## Verificación

| Fecha | Qué | Método | Resultado |
| ------ | ------ | ------ | ------ |
| 2026-12-06 | Bloque Discos | `go test ./...` | `ok github.com/stabilitopatricio-cell/atenea/internal/sistema 1.097s` |
| 2026-12-06 | Repositorio | `git status`, `git branch -a`, `git log --graph` | Working tree limpio, `main` alineado con `origin/main`, sin ramas huérfanas |

--------------------------------------------------------------------------------

> - Documento diseñado por Dédalo.

> - Revisado y validado por Stapaher.