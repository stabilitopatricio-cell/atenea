# Módulos — Documentación de diseño

Documentación de diseño de cada módulo de Atenea.

## Objeto de existencia

**Qué contiene:** un documento por módulo, escrito **antes** de implementarlo, que
define qué hace, qué no hace y cómo se sabrá que está terminado.

**Qué no contiene:** notas de implementación diarias (esas van en `bitacora/`),
código fuente, ni documentación de bibliotecas externas (esa vive en `biblioteca/`).

## Protocolo

- **Nombre:** `0X-nombre.md`, con `0X` el número de módulo y `nombre` conforme a [convenciones](../02-convenciones.md#2-nombres-de-archivos-y-carpetas).
- **Un documento por módulo**, escrito antes de implementar. El documento es el
  plano: evita improvisar y sirve de checklist durante la implementación.
- **Estructura interna:** objetivo, alcance, no-alcance, dependencias, decisiones
  de diseño, funciones previstas, criterios de cierre y riesgos.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.