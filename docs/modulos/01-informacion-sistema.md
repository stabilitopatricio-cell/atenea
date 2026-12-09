# Módulo 1 — Información del sistema

Documento de diseño. Se escribe **antes** de implementar el módulo y se actualiza progresivamente durante la implementación.

| Campo | Valor |
| ------ | ------ |
| **Módulo** | 1 |
| **Estado** | En curso |
| **Última revisión** | 2026-12-09 |

--------------------------------------------------------------------------------

## 1. Objetivo

Mostrar por consola información de los recursos del sistema: uso de CPU, memoria RAM, espacio en disco y procesos en ejecución. **Solo lectura.**

--------------------------------------------------------------------------------

## 2. Alcance

* Obtener y mostrar uso de CPU por núcleo lógico.
* Obtener y mostrar número de núcleos (físicos y lógicos).
* Obtener y mostrar uso de memoria RAM (total, usada, libre, porcentaje).
* Obtener y mostrar espacio ocupado/libre por cada disco o partición montada.
* Listar procesos en ejecución (PID y nombre).

--------------------------------------------------------------------------------

## 3. No-alcance

* **No modifica** nada del sistema.
* **No mata procesos** (eso será el Módulo 3).
* **No tiene interfaz gráfica**: salida por consola.
* **No guarda histórico** ni logs persistentes.
* **No distingue** qué procesos son del sistema y cuáles del usuario.
* **No filtra ni ordena** procesos por criterios configurables (versión inicial).
* **No es multiplataforma**: se diseña para Windows. Aunque gopsutil funcione en otros sistemas, no se probará ni se garantizará fuera de Windows (versión inicial).

--------------------------------------------------------------------------------

## 4. Dependencias

| Dependencia | Tipo | Uso |
| ------ | ------ | ------ |
| github.com/shirou/gopsutil/v4/cpu | Externa | Uso de CPU y número de núcleos |
| github.com/shirou/gopsutil/v4/mem | Externa | Información de memoria RAM |
| github.com/shirou/gopsutil/v4/disk | Externa | Particiones y espacio en disco |
| github.com/shirou/gopsutil/v4/process | Externa | Listado de procesos |
| fmt | Estándar | Formateo de salida por consola |
| time | Estándar | Intervalo de medida para cpu.Percent |

Todas las firmas verificadas contra la documentación oficial (ver `biblioteca/gopsutil/README.md`).

--------------------------------------------------------------------------------

## 5. Decisiones de diseño

| # | Decisión | Razón |
| ------ | ------ | ------ |
| 1 | **Un paquete internal/sistema/ con un archivo por recurso** | Simple, legible, sin sobreestructura. Migrable a subpaquetes si crece |
| 2 | **main corto: delega en sistema** | Coherente con la convención: la lógica vive en internal/, no en cmd/ |
| 3 | **Cada función de obtención devuelve su resultado y su error** | El llamante decide qué hacer con el fallo; no se oculta (§14.3) |
| 4 | **Un fallo parcial no aborta el módulo** | Si la CPU falla pero la memoria no, se muestra lo que se pueda y se informa del fallo parcial (§14.1) |
| 5 | **Salida por consola con secciones separadas** | Legibilidad; cada bloque con su encabezado |
| 6 | **Intervalo de cpu.Percent breve (1s)** | Muestra representativa sin bloquear la ejecución |

--------------------------------------------------------------------------------

## 6. Funciones previstas y arquitectura

Siguiendo la Sección 14.3 de `02-convenciones.md`, se mantiene la separación estricta entre **obtención de datos** (devuelve struct/error, testeable) y **presentación** (escribe en consola, verificación manual).

| Función | Paquete | Responsabilidad | Tipo | Estado |
| ------ | ------ | ------ | ------ | ------ |
| R A M |||||
| `ObtenerInfoRAM` | sistema | Obtener métricas de memoria RAM | Obtención | **Completado y testeado** |
| `MostrarInfoRAM` | sistema | Formatear y mostrar en consola la RAM | Presentación | **Completado y verificado** |
| C P U |||||
| `ObtenerNumNucleos` | sistema | Obtener número de núcleos físicos y lógicos | Obtención | **Completado y testeado** |
| `ObtenerNombreCPU` | sistema | Obtener nombre y modelo del procesador | Obtención | **Completado y testeado** |
| `ObtenerTemperaturasCPU` | sistema | Obtener sensores de temperatura del sistema | Obtención | **Completado y testeado** |
| `ObtenerUsoCPU` | sistema | Obtener porcentaje de uso por núcleo lógico | Obtención | **Completado y testeado** |
| `MostrarInfoCPU` | sistema | Formatear y mostrar en consola la CPU | Presentación | **Completado y verificado** |
| D I S C O S |||||
| `ObtenerInfoDiscos` | sistema | Obtener particiones y espacio de discos | Obtención | **Completado y testeado** |
| `MostrarInfoDiscos` | sistema | Formatear y mostrar en consola los discos | Presentación | **Completado y verificado** |
| P R O C E S O S |||||
| `ObtenerProcesos` | sistema | Obtener lista de procesos activos | Obtención | Pendiente |
| `MostrarProcesos` | sistema | Formatear y mostrar en consola los procesos | Presentación | Pendiente |
| I N T E G R A C I Ó N   F I N A L |||||
| `MostrarInformacion` | sistema | Orquestar la llamada a los cuatro bloques de presentación | Orquestador | Pendiente de integración final |

`main` llamará únicamente a `MostrarInformacion`.

--------------------------------------------------------------------------------

## 7. Criterios de cierre

* El programa compila sin errores ni advertencias relevantes.
* Ejecutado en Windows, imprime los cuatro bloques (CPU, RAM, discos, procesos).
* Los valores son razonablemente coherentes con el Administrador de tareas de Windows (no se exige exactitud al decimal; sí orden de magnitud y tendencia).
* El código pasa por `gofmt`.
* El documento de módulo, el `CHANGELOG.md` y el glosario están actualizados.
* Prueba manual y automatizada documentadas.

--------------------------------------------------------------------------------

## 8. Riesgos previstos

| Riesgo | Detección | Mitigación |
| ------ | ------ | ------ |
| Diferencias entre versiones de Windows en los datos devueltos | Comparar con Administrador de tareas en el equipo de desarrollo | Documentar la versión de Windows usada en la prueba |
| Permisos insuficientes para datos de procesos | Error devuelto por `process.Processes()` | Informar del fallo parcial; no abortar el módulo |
| Cambios de API en gopsutil entre versiones | Fallo de compilación | Verificar contra `biblioteca/gopsutil/README.md` antes de escribir código |
| Salida ilegible con muchos discos o procesos | Prueba manual | Formateo claro; si es necesario, paginar o truncar en versión futura |

--------------------------------------------------------------------------------

## Verificación

| Fecha | Función | Método | Resultado |
| ------ | ------ | ------ | ------ |
| R A M ||||
| 2026-11-21 | `ObtenerInfoRAM` | `go test ./...` | Test pasa: datos no nulos, Total > 0, UsedPercent en rango |
| 2026-11-21 | `MostrarInfoRAM` | Ejecución en Windows; comparación con Administrador de tareas | Valores coherentes en orden de magnitud. Precisión: 2 decimales (Atenea) vs. 1 decimal (Windows), aceptado |
| C P U ||||
| 2026-11-27 | `ObtenerNumNucleos` | `go test ./...` | Test pasa: número de núcleos > 0 y lógicos ≥ físicos |
| 2026-11-27 | `ObtenerNombreCPU` | `go test ./...` | Test pasa: nombre no vacío |
| 2026-11-27 | `ObtenerTemperaturasCPU` | `go test ./...` | Test pasa (o SKIP si WMI no expone sensores) |
| 2026-11-27 | `ObtenerUsoCPU` | `go test ./...` | Test pasa: valores por núcleo en rango [0-100] |
| 2026-11-27 | `MostrarInfoCPU` | Ejecución en Windows; comparación con Administrador de tareas | Muestra nombre, núcleos y temperatura correctamente. |
| 2026-12-07 | `MostrarInfoCPU` | Ejecución en Windows; comparación con Administrador de tareas | Se añade el desglose de uso por núcleo lógico. |
| D I S C O S ||||
| 2026-12-05 | `ObtenerInfoDiscos` | `go test ./...` | Test pasa: detecta particiones activas, valida `Path` no vacío, `Total` > 0 y `UsedPercent` en rango [0-100%]. Tolerancia a fallos en unidades inaccesibles confirmada. |
| 2026-12-05 | `MostrarInfoDiscos` | Ejecución manual (`go run cmd/atenea/main.go`); comparación con Administrador de tareas | Bloque formateado en GB (Total, Usado, Libre) y porcentaje de uso por partición presentado correctamente en consola. **NOTA:** No tengo información del tipo de formato de archivos (Quedará pendiente de solucionar en alguna refactorización), no obstante es coincidente con el administrador de tareas |

--------------------------------------------------------------------------------

## 9. Registro de cambios de este documento

| Fecha | Cambio |
| ------ | ------ |
| 2026-11-21 | Creación inicial del diseño. |
| 2026-11-22 | Registrada la verificación de las funciones de RAM. |
| 2026-11-27 | Registrada la verificación de las funciones de CPU. |
| 2026-12-03 | Actualización de estado a "En curso", desglose explícito de funciones `Obtener*`/`Mostrar*` en la Sección 6 (§14.3) y actualización del cuadro de verificación. |
| 2026-12-05 | Registrada la implementación y verificación automatizada/manual del bloque de Discos (`discos.go` y `discos_test.go`). |
| 2026-12-08 | Sustitución de `ObtenerInfoCPU` (inexistente) por las cuatro funciones reales del bloque CPU en la Sección 6, y reestructuración de la tabla. |
| 2026-12-09 | Aplicación de deuda técnica del paquete `sistema`: return en RAM, UsedPercent y formato GB en Discos, eliminación del global de CPU, formato de logs de test. Alcance §2 ajustado a "solo por núcleo". |
| 2026-12-09 | En `MostrarInfoRAM` se añade `return` tras "no disponible" para evitar panic si `ObtenerInfoRAM` falla |
| 2026-12-09 | En `MostrarInfoDiscos` se usa `unidad.UsedPercent` en lugar de calcular a mano; se elimina riesgo de división por cero. Formato `%.2f` en GB |
| 2026-12-09 | En `MostrarInfoCPU` se elimina la impresión del uso global rota (`%.1f` sobre slice); se conserva solo el desglose por núcleo |


--------------------------------------------------------------------------------

> - Documento diseñado por Dédalo.

> - Revisado y validado por Stapaher.
