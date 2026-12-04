# internal — Lógica interna del proyecto

Lógica interna de los módulos de Atenea.

## Objeto de existencia

**Qué contiene:** la lógica de cada módulo, organizada en una subcarpeta por módulo
con lógica propia.

El nombre `internal` es especial en Go: marca el código como privado del módulo y
prohíbe importarlo desde fuera del proyecto. Es exactamente lo que se quiere para
el motor de Atenea.

**Qué no contiene:** puntos de entrada de ejecutables (esos viven en `cmd/`) ni
documentación (esa vive en `docs/`).

## Protocolo

- **Una subcarpeta por módulo con lógica propia**, nombrada conforme a [convenciones](../docs/02-convenciones.md#2-nombres-de-archivos-y-carpetas).
- **Cada subcarpeta lleva su propio `README.md`** conforme a [convenciones](../docs/02-convenciones.md#13-readme-de-carpeta).

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.