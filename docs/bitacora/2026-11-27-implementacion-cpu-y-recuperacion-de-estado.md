# 2026-11-27 — Implementación de CPU y recuperación de estado

**Contexto:** Implementación del bloque de CPU del Módulo 1 (núcleos, nombre,
temperatura, uso) y alineación de la función de presentación de RAM. Durante el
trabajo se produjo la pérdida del historial de la conversación entre los autores;
el estado del proyecto se reconstruyó íntegramente desde los archivos en disco.

---

## Decisiones

| # | Decisión | Detalle |
|---|---|---|
| 1 | **Alineación de `MostrarInfoRAM` con `MostrarInfoCPU`** | Ninguna función `Mostrar*` devuelve error. Si el getter falla, se muestra "no disponible" y se continúa. Coherente con "un fallo parcial no aborta el módulo" |
| 2 | **`main` no gestiona errores de presentación** | Se simplifica: llama a las funciones `Mostrar*` sin comprobar retorno. El orquestador no necesita saber si un dato se pudo mostrar |
| 3 | **Observaciones estéticas pospuestas** | Godoc copiado, formato `%2.f`, saltos de línea en errores, `%v` sobre slice, mezcla `Println`/`Printf`: se corregirán en una refactorización visual posterior. Se distingue de lo funcional, que no se pospone |
| 4 | **SKIP como resultado válido del test de temperatura** | En el equipo de desarrollo, WMI no expone sensores de temperatura. El test hace SKIP explícito, no fallo. Es información válida: documenta una limitación real de la plataforma |
| 5 | **API real de temperatura: `sensors.SensorsTemperatures()`** | La documentación oficial de gopsutil v4 expone esta función, no `sensors.Temperatures()` como se había indicado de memoria. Confirma la regla de la Biblioteca como fuente de verdad |
| 6 | **Momento de la documentación formalizado** | Diseño antes; bitácora y verificación después, de inmediato; glosario continuo; CHANGELOG al cerrar hito. Registrado en `02-convenciones.md` |

---

## Alternativas consideradas y descartadas

| Alternativa | Motivo del descarte |
|---|---|
| **`MostrarInfoCPU` devuelve error si todos los getters fallan** | Complica `main` sin beneficio claro: el orquestador no necesita gestionar fallos de presentación. La opción elegida es más simple |
| **Corregir las observaciones estéticas ahora** | Se mezclarían cambios funcionales con estéticos en el mismo commit, dificultando la revisión. Se posponen agrupadas |
| **Fallar el test de temperatura en equipos sin sensores** | El SKIP es correcto: la ausencia de sensores no es un defecto del código, es una limitación de la plataforma |
| **Reconstruir el estado desde la memoria de los autores** | Imposible y no fiable. La reconstrucción se hizo desde los archivos en disco, que son la fuente de verdad |

---

## Lecciones

| Lección | Detalle |
|---|---|
| **La documentación en disco funcionó como red de seguridad** | La pérdida del historial no afectó al proyecto porque cada decisión, diseño y verificación estaba escrita. La memoria de los autores no es fuente de verdad; los archivos sí |
| **Los tests con SKIP son información, no fallo** | Un SKIP documenta una limitación real de la plataforma. Es más honesto que forzar un test que pase artificialmente |
| **La verificación contra fuentes oficiales detecta errores de memoria** | `sensors.SensorsTemperatures()` vs. `sensors.Temperatures()`: un caso más que justifica la regla de la Biblioteca |

---

## Consecuencias

- **`main.go` se simplifica:** llama a `MostrarInfoRAM()` sin comprobar retorno.
- **`ram.go` y `ram_test.go` actualizados:** `MostrarInfoRAM` ya no devuelve `error`; su test queda como smoke test mínimo.
- **El bloque de CPU está implementado y verificado:** cinco funciones en `cpu.go`, cuatro tests (tres PASS, uno SKIP).
- **Queda pendiente:** refactorización visual (estética) y las funciones de discos y procesos del Módulo 1.
- **La regla del momento documental** queda registrada en convenciones.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.