# 2026-11-21 — Elección de gopsutil frente a syscall

**Contexto:** Durante la implementación de la primera función del Módulo 1
(`MostrarInfoMemoria`), surge la pregunta de si la biblioteca estándar de Go puede
obtener información del sistema sin depender de bibliotecas externas.

---

## Decisiones

| # | Decisión | Detalle |
|---|---|---|
| 1 | **Usar `gopsutil` v4 como fuente de información del sistema** | API limpia, legible, multiplataforma, mantenida por la comunidad |
| 2 | **Descartar por ahora `syscall` directo** | Requiere `unsafe.Pointer`, definición manual de structs de Windows y llamadas de bajo nivel. Se pospone como posible mejora futura si surge la ocasión |
| 3 | **Descartar `runtime.MemStats`** | Mide la memoria del **runtime de Go** (heap, stack, garbage collector), no la memoria del sistema operativo. No sirve para el objetivo del módulo |
| 4 | **Registrar la API usada en `biblioteca/gopsutil/README.md`** | Fuente de verdad de las firmas verificadas |

---

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
|---|---|
| **`syscall` + `unsafe.Pointer` sobre `kernel32.dll`** | Código de bajo nivel, específico de Windows, propenso a errores sutiles. Mayor esfuerzo de lectura y mantenimiento. Funcionalmente posible, pero no para la fase actual |
| **`runtime.MemStats`** | Mide la memoria del propio programa Go, no la del sistema. Responde a otra pregunta |
| **`golang.org/x/sys/windows`** | Más limpio que `syscall` puro, pero sigue siendo código de bajo nivel específico de plataforma. Misma valoración que `syscall` |
| **Implementar ambas vías y comparar** | Sobreingeniería: duplica el trabajo de un módulo que es de solo lectura |

---

## Consecuencias

- **Dependencia externa registrada:** `github.com/shirou/gopsutil/v4 v4.26.10` en `go.mod`, con sus dependencias transitivas en `go.sum` (marcadas `// indirect`).
- **La Biblioteca es la fuente de verdad:** las firmas verificadas viven en `biblioteca/gopsutil/README.md`. Cualquier duda sobre la API se consulta allí antes que en la memoria.
- **Migración futura posible, no planificada:** si en algún momento se decide prescindir de dependencias externas, la vía `syscall` queda documentada como alternativa. No hay compromiso de hacerlo.
- **Patrón aplicable a los módulos 2 y 3:** la misma lógica (`gopsutil` ahora, `syscall` como mejora futura) se aplicará a la limpieza de temporales y a la gestión de procesos, que también se beneficiarán de una API multiplataforma.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.