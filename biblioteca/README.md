# Biblioteca — Índice de fuentes

Documentación oficial de todo lenguaje, biblioteca, API y recurso utilizado en Atenea.
**Regla:** ante cualquier duda técnica, prevalece lo que diga esta documentación sobre
la memoria de cualquiera de los autores.

## Índice

| Tema | Recurso | Ubicación local | Estado |
|---|---|---|---|
| Go — lenguaje | Documentación oficial de Go | `go/` | Disponible |
| Go — módulos | Referencia de Go Modules | `go/modules/` | Pendiente |
| gopsutil | Documentación oficial del paquete | `gopsutil/` | Pendiente |
| Win32 API | Documentación oficial de Microsoft | `api-win32/` | Pendiente |
| Git | Documentación oficial | `git/` | Pendiente |
| Markdown | Guía de referencia | `markdown/` | Pendiente |
| Licencias | Textos de MIT, Apache 2.0 y GPL | `licencias/` | Pendiente |

## Cómo se añade una fuente

1. Se crea la carpeta del tema si no existe.
2. Se guarda la referencia (enlace y, si es posible, copia local del texto).
3. Se actualiza esta tabla: tema, recurso, ubicación y estado (`Disponible`).
4. Se anota la fecha de consulta.

## Criterios de estructuración

La Biblioteca se organiza por **procedencia y función**, no por tecnología.

| Criterio | Aplicación |
|---|---|
| **Un directorio por tema con entidad propia** | No se crea una carpeta hasta que exista material real que meter en ella. Una carpeta vacía es una promesa, no una estructura. |
| **Procedencia oficial vs. terceros** | `go/` contiene lo que publica el equipo de Go. Las bibliotecas y APIs de terceros (`gopsutil`, `api-win32`) van en la raíz mientras sean pocas. |
| **Herramientas de desarrollo** | `git/` y `markdown/` agrupan herramientas y formatos que usa el desarrollador, no el programa. |
| **Textos legales** | `licencias/` agrupa los textos de licencias de software. |
| **Agrupación diferida** | Cuando existan **tres o más recursos de la misma naturaleza** (por ejemplo, dependencias externas), se valorará crear una carpeta común (`dependencias/`) y agruparlos dentro. Antes de ese umbral, cada recurso vive en la raíz. |
| **README obligatorio** | Todo directorio nace con su `README.md` explicando función y qué debe/no debe contener. |

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.