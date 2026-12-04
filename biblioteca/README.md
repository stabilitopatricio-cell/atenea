# Biblioteca — Documentación oficial de referencia

Documentación oficial de todo lenguaje, biblioteca, API y recurso utilizado en Atenea.

**Regla:** ante cualquier duda técnica, prevalece lo que diga esta documentación sobre
la memoria de cualquiera de los autores.

## Objeto de existencia

**Qué contiene:** documentación oficial (enlaces y, cuando sea posible, copia local
del texto) de las herramientas, lenguajes, bibliotecas y APIs que usa el proyecto.

**Qué no contiene:** código del proyecto, apuntes personales, tutoriales no oficiales,
ni documentación de recursos que el proyecto no use. Tampoco contiene documentación
de una versión distinta a la que usa el proyecto.

## Protocolo

### Cómo se añade una fuente

1. Se crea la carpeta del tema si no existe.
2. Se guarda la referencia (enlace y, si es posible, copia local del texto).

### Criterios de estructuración

| Criterio | Aplicación |
|---|---|
| **Un directorio por tema con entidad propia** | No se crea una carpeta hasta que exista material real que meter en ella. Una carpeta vacía es una promesa, no una estructura. |
| **Procedencia oficial vs. terceros** | `go/` contiene lo que publica el equipo de Go. Las bibliotecas y APIs de terceros (`gopsutil`, `api-win32`) van en la raíz mientras sean pocas. |
| **Herramientas de desarrollo** | Ej: `git/`, `markdown/`, etc. Agrupan herramientas y formatos que usa el desarrollador. |
| **Textos legales** | Ej: `licencias/`. Agrupa los textos de licencias de software. |
| **Agrupación diferida** | Cuando existan **tres o más recursos de la misma naturaleza** (por ejemplo, dependencias externas), se valorará crear una carpeta común (`dependencias/`) y agruparlos dentro. Antes de ese umbral, cada recurso vive en la raíz. |
| **README obligatorio** | Ver [convenciones](../docs/02-convenciones.md#13-readme-de-carpeta) |
| **Versión de la fuente** | Todo archivo de documentación de la biblioteca declara en su cabecera la fuente que documenta y la versión de referencia. Cuando la fuente no se versione (por ejemplo, documentación consultada online sin versión fija), se declara "no aplica" de forma explícita. El `README.md` de la carpeta declara el objeto y el protocolo, no la versión: la versión describe el contenido, y el contenido vive en los archivos, no en el README. |

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.