# sistema — Lógica del módulo de información del sistema

Funciones que obtienen y muestran información de los recursos del sistema.

## Objeto de existencia

**Qué contiene:** las funciones que obtienen y muestran información de los recursos
del sistema (RAM, CPU, discos, procesos), con un archivo por recurso.

**Qué no contiene:** el punto de entrada del ejecutable (vive en `cmd/`) ni la
documentación de diseño del módulo (esa vive en `docs/modulos/`).

## Protocolo

- **Un archivo por recurso**, nombrado `recurso.go`, con su test en `recurso_test.go`.
- **Separación obtención / presentación:** las funciones que obtienen datos devuelven
  valor y error; las que muestran por consola formatean y escriben.

Las convenciones [convenciones de nombrado](../../docs/02-convenciones.md#2-nombres-de-archivos-y-carpetas) y [convenciones de pruebas](../../docs/02-convenciones.md#11-pruebas).

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.