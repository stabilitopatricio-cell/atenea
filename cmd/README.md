# cmd/

Ejecutables del proyecto Atenea.

**Función:** albergar el punto de entrada de cada binario que produce el proyecto.
Cada subcarpeta corresponde a un ejecutable, nombrado según el binario resultante.

**Qué debe haber aquí:**
- Una subcarpeta por ejecutable (`cmd/atenea/`, `cmd/<otro>/` cuando exista).
- Dentro de cada una, un `main.go` corto: arrancar, invocar los módulos, terminar.

**Qué NO va aquí:** lógica de negocio. Esa vive en `internal/`. Si `main.go` crece
más allá de unas pocas líneas, algo se ha colocado mal.

## Índice

| Subcarpeta | Ejecutable | Estado |
|---|---|---|
| `atenea/` | `atenea.exe` | En construcción (Módulo 1) |

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.