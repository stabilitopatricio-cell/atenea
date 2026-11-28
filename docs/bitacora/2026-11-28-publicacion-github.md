# 2026-11-28 — Publicación del repositorio en GitHub

**Contexto:** Tras el cierre del bloque RAM y CPU del Módulo 1, el proyecto tiene
suficiente entidad para publicarse. Se decide subir el repositorio a GitHub y se
toman las decisiones asociadas: visibilidad, canal de reporte de vulnerabilidades,
protección de rama y estrategia de etiquetado.

---

## Decisiones

| # | Decisión | Detalle |
|---|---|---|
| 1 | **Repositorio público** | Visible para cualquiera. Coherente con el objetivo formativo y con la aceptación explícita de sugerencias constructivas |
| 2 | **Canal de reporte de vulnerabilidades: reporte privado de GitHub (opción C)** | No expone correo personal. GitHub gestiona el aviso privado (draft advisory). Se activa en `Settings → Advanced Security → Private vulnerability reporting` |
| 3 | **Protección de la rama `main`** | Requiere PR antes de merge, sin aprobaciones obligatorias (un solo desarrollador), sin force-push, sin borrado, incluidos administradores. Fuerza el flujo profesional desde el principio |
| 4 | **Escaneo de secretos y push protection activados** | GitHub analiza el historial y bloquea el push si detecta credenciales antes de que entren al repositorio |
| 5 | **Dependabot activado** | Alertas de vulnerabilidades en dependencias y PRs automáticos de parcheo. `gopsutil` y sus transitivas quedan vigiladas |
| 6 | **Tag pendiente de decisión** | Se barajan `v0.0.1` y `v0.1.0`. Se decide al final, tras el push. El tag no se mueve una vez publicado |
| 7 | **README y SECURITY.md redactados antes del push** | Ambos documentos forman parte de la primera impresión del repositorio y se commitean antes de publicar |

---

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
|---|---|
| **Repositorio privado** | Contradice el objetivo formativo y la apertura a sugerencias. La fase inicial no contiene secretos ni datos sensibles |
| **Canal de reporte: correo personal en SECURITY.md (opción A)** | Expone el correo en un documento público. Aunque ya es visible en los commits, el reporte privado de GitHub centraliza y protege mejor |
| **Canal de reporte: alias de correo (opción B)** | Requiere crear y mantener un alias. La opción C no necesita infraestructura adicional |
| **Sin protección de rama** | Para un solo desarrollador parece excesivo, pero establece el hábito correcto y protege `main` de errores accidentales |
| **Badges en el README** | Prematuro: no hay CI ni versiones publicadas que mostrar. Se valorará cuando existan |
| **Tag `v0.0.1`** | SemVer y las convenciones de Go sugieren `v0.1.0` para la primera versión con funcionalidad. Decisión final pendiente |

---

## Consecuencias

- **El repositorio se publica** en `https://github.com/stabilitopatricio-cell/atenea` (público).
- **Cada cambio en `main` pasará por PR.** Aunque el desarrollador sea uno, el flujo queda establecido.
- **Los secretos quedan protegidos** antes de entrar al repositorio (push protection).
- **Las dependencias quedan vigiladas** por Dependabot.
- **El CHANGELOG mantiene `[No publicado]`** hasta que se cree el tag. Al crearlo, el contenido se mueve a `[v0.x.0] - fecha`.
- **Queda pendiente:** crear el tag, configurar los ajustes de seguridad en GitHub y verificar que el primer push pasa las protecciones.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.