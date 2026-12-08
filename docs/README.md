# docs — Documentación interna del proyecto

Documentación interna del proyecto Atenea.

## Objeto de existencia

**Qué contiene:** la documentación normativa, descriptiva y de seguimiento del
proyecto: los documentos de nivel general, el registro de decisiones, el diseño
de cada módulo y el glosario de identificadores.

**Qué no contiene:** código fuente, binarios, ni documentación oficial de terceros
(esa vive en `biblioteca/`).

## Protocolo

- **Documentos de nivel general:** prefijo numérico (`00-`, `01-`, `02-…`) que fija
  su orden de lectura.
- **Carpetas**: De ser necesaria una carpeta, se creará cuando existan al menos 3 archivos que la justifiquen.

- **Índice de navegación:** si se necesita, se crea `indice.md` en esta carpeta.
  + Es un archivo mutable que lista los documentos existentes y su función. No se considera documentación normativa.

| Regla | Detalle |
|---|---|
| Estructura | Tabla Documento - Función . Primero los documentos en orden numérico, después las carpetas. |
| Qué no incluye | Estado, fechas de modificación ni resumen de contenido. Solo nombre y función en una línea. |
| Cuándo se actualiza | Al añadir, eliminar o renombrar un documento de nivel general o una carpeta. |
    
Ejemplo:

| Documento | Función |
|---|---|
| `00-ejemplo.md` | Función del documento |
---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.