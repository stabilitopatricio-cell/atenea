# internal/

Lógica interna de los módulos de Atenea.

Cada módulo tendrá su propia subcarpeta (por ejemplo, `internal/sistema/`,
`internal/limpieza/`, `internal/procesos/`).

El nombre `internal` es especial en Go: indica que este código es privado del
proyecto y no puede importarse desde fuera del módulo. Es exactamente lo que
queremos para el motor de Atenea.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.