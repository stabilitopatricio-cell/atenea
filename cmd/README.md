# cmd — Ejecutables del proyecto

Ejecutables del proyecto Atenea.

## Objeto de existencia

**Qué contiene:** el punto de entrada de cada binario que produce el proyecto.
Cada subcarpeta corresponde a un ejecutable, nombrado según el binario resultante.

**Qué no contiene:** lógica de negocio. Esa vive en `internal/`. Si `main.go`
crece más allá de unas pocas líneas, algo se ha colocado mal.

## Protocolo

- **Una subcarpeta por ejecutable**, nombrada según el binario resultante.
- **Dentro de cada subcarpeta, un `main.go` corto:** arrancar, invocar los módulos,
  terminar. El rol de `main` está definido en [convenciones](../docs/02-convenciones.md).

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.