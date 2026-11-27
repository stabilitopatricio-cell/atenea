# 2026-11-22 — Implementación de RAM y lecciones de diseño

**Contexto:** Primera implementación funcional del Módulo 1 (información de memoria
RAM). Durante el proceso surgieron decisiones de nomenclatura, de estructura y de
testing que conviene registrar, así como una confusión conceptual entre "testear una
función" y "testear un test" que se aclaró en el proceso.

---

## Decisiones

| # | Decisión | Detalle |
|---|---|---|
| 1 | **Separación obtención / presentación** | `ObtenerInfoRAM` (devuelve el dato, testeable) + `MostrarInfoRAM` (formatea y escribe, verificación manual) |
| 2 | **Archivo renombrado `memoria.go` → `ram.go`** | "RAM" es más preciso que "memoria" (que puede incluir swap, caché). Coherente con los nombres de función |
| 3 | **Funciones renombradas a `ObtenerInfoRAM` / `MostrarInfoRAM`** | Terminología de dominio universalmente entendida |
| 4 | **Rechazado `leer-RAM.go`** | Incumple tres reglas de la convención: minúsculas, separador `_` para `.go`, una sola palabra. En Go, los archivos describen el **tema**, no la acción |
| 5 | **Rol de `main.go`: orquestador, no presentador** | `main` coordina módulos; no formatea ni interactúa con el usuario. Se mantiene corto cuando haya decenas de módulos |
| 6 | **Paquete de presentación: pospuesto** | Con una sola función de presentación, crear un paquete es sobreestructura. Se evaluará cuando existan dos o más. "Con datos, no con previsiones" |
| 7 | **Smoke test para `MostrarInfoRAM`** | Verifica que no devuelve error. No verifica la salida impresa (eso es verificación manual) |
| 8 | **Logs persistentes de tests: rechazados** | `go test -v` da el detalle cuando se necesita. La permanencia vive en Git y en bitácora. Un archivo de logs sería ruido y mantenimiento sin beneficio |
| 9 | **Ejercicio de inyección de dependencias: revertido** | Se implementó como ejercicio formativo (pasar `ObtenerInfoRAM` como parámetro a `MostrarInfoRAM`), se comprendió el patrón, y se revirtió. La rama de error de esta función es trivial; el coste (firma más compleja, `main` más verboso) no se justifica sin lógica real que testear |

---

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
|---|---|
| **Mantener `memoria.go`** | "RAM" es más preciso y coherente con los nombres de función |
| **`leer-RAM.go`** | Nombra la acción, no el tema; incumple la convención de nombres de archivo |
| **Paquete `interfaz-CLI` ahora** | Sobreestructura preventiva: una sola función de presentación. El nombre además incumplía la convención de nombres de paquete (minúsculas, una palabra) |
| **`main` como presentador** | Contradice su rol de orquestador; crecería sin control al añadir módulos |
| **Testear `MostrarInfoRAM` capturando `stdout`** | Engorroso y frágil. La presentación se verifica manualmente |
| **Persistir logs de tests** | No es la práctica idiomática de Go. Duplica lo que ya vive en Git y bitácora |
| **Mantener la inyección de dependencias** | El patrón es correcto pero se aplicó a un caso sin lógica real. Se aplicará cuando el Módulo 2 introduzca ramas de error con lógica propia |

---

## Correcciones conceptuales

Durante la sesión se produjo una doble confusión entre los autores que conviene registrar:

| Concepto | Aclaración |
|---|---|
| **"Testear una función"** | Verificar el comportamiento de código de producción. Útil cuando hay lógica que pueda fallar |
| **"Testear un test"** | Verificar el código del propio test. **No es práctica estándar:** si el test A tiene un bug, necesitarías un test B; si B lo tiene, un C. Regresión infinita |
| **Cómo se verifica un test** | Por inspección visual (los tests se escriben simples a propósito) y por herramientas de cobertura (`go test -cover`), no con otros tests |
| **Qué revela una rama de test nunca ejecutada** | Que no hay caso que la dispare. Si es importante, se busca un caso; si no, se acepta y se documenta |

---

## Consecuencias

- **`ram.go` queda con dos funciones:** `ObtenerInfoRAM` (sin cambios) y `MostrarInfoRAM` (sin parámetros, revirtiendo la inyección).
- **`main.go` llama a `sistema.MostrarInfoRAM()`** sin argumentos.
- **`ram_test.go` queda con dos tests:** `TestObtenerInfoRAM` (datos sanos) y `TestMostrarInfoRAM` (smoke test).
- **El patrón de inyección de dependencias queda aprendido** y se aplicará en el Módulo 2, donde las ramas de error tengan lógica real.
- **El rol de `main` queda fijado:** orquestador. Esto condicionará la decisión futura sobre el paquete de presentación.
- **La regla "con datos, no con previsiones"** se aplica: la decisión sobre el paquete de presentación se toma con dos funciones implementadas, no con una.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.