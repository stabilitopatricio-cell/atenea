# Atenea — Hoja de ruta

Plan general de módulos, estado de avance y criterios globales de cierre. Este documento es la fuente única de verdad para el estado del proyecto.

| Campo | Valor |
| ------ | ------ |
| **Proyecto** | Atenea |
| **Última revisión** | 2026-12-05 |
| **Estado global** | Módulo 0 cerrado; Módulo 1 en curso |

---

## 1. Principios de planificación y criterios globales de cierre

1. **Un módulo a la vez**: No se inicia el diseño o implementación de un nuevo módulo hasta cerrar oficialmente el anterior.
2. **Criterios de cierre de un módulo**:
   * Documento de diseño en `docs/modulos/0X-*.md` redactado y actualizado.
   * El código compila sin errores ni advertencias.
   * Pruebas automatizadas en verde (`go test ./...` pasa sin fallos).
   * Prueba manual verificada y registrada en la sección "Verificación" del documento del módulo.
   * Registros en [`docs/bitacora/`](../docs/bitacora/), [`docs/03-glosario.md`](../docs/03-glosario.md) y [`CHANGELOG.md`](../CHANGELOG.md) actualizados.

---

## 2. Resumen de estado de módulos

| Nº | Módulo | Objetivo principal | Estado |
| ------ | ------ | ------ | ------ |
| 0 | Base del proyecto | Estructura del repositorio, entorno de desarrollo y convenciones | **Completado** (2026-11-28) |
| 1 | Información del sistema | Consulta en consola de CPU, RAM, discos y procesos (solo lectura) | **En curso** |
| 2 | Limpieza de temporales | Identificación y borrado seguro de archivos temporales con confirmación | Pendiente |
| 3 | Gestión de procesos | Listado avanzado y finalización de procesos seleccionados | Pendiente |
| 4 | Registro de Windows | Consulta de claves del registro (fase avanzada) | Pendiente |

---

## 3. Detalle y desglose del Módulo en curso

### Módulo 1 — Información del sistema

* **Estado general**: En curso.
* **Documento de diseño**: [`docs/modulos/01-informacion-sistema.md`](../docs/modulos/01-informacion-sistema.md).
* **Desglose de bloques de trabajo**:
  1. **Bloque RAM**: Obtención (`ObtenerInfoRAM`) y presentación (`MostrarInfoRAM`). **Completado y verificado**.
  2. **Bloque CPU**: Obtención (`ObtenerInfoCPU`) y presentación (`MostrarInfoCPU`). **Completado y verificado**.
  3. **Bloque Discos**: Obtención (`ObtenerInfoDiscos`) y presentación (`MostrarInfoDiscos`) de espacio y particiones. **Completado y verificado**.
  4. **Bloque Procesos**: Obtención y presentación de procesos activos (PID y nombre). **Pendiente**.
  5. **Refactorización estética pospuesta**: Ajustes de formato (`%2.f`, saltos de línea y comentarios). **Pendiente tras completar la funcionalidad**.

---

## 4. Planificación de módulos futuros

| Nº | Módulo | Dependencias directas | Notas de alcance |
| ------ | ------ | ------ | ------ |
| 2 | Limpieza de temporales | Módulo 0 | Requiere confirmación previa antes de borrar. |
| 3 | Gestión de procesos | Módulo 1 | Amplía el bloque de lectura del Módulo 1 permitiendo interacción. |
| 4 | Registro de Windows | Módulo 0, Módulo 3 | Fase avanzada de interacción con APIs de Windows. |

---

## Registro de cambios de este documento

| Fecha | Cambio |
| ------ | ------ |
| 2026-11-18 | Creación de la hoja de ruta preliminar. |
| 2026-11-21 | Inclusión de pruebas automatizadas en criterios de cierre. |
| 2026-12-03 | Depuración documental: actualización al estado real (Módulo 0 cerrado, Módulo 1 en curso por bloques) y eliminación de duplicidades con los documentos de diseño. |
| 2026-12-05 | Actualización del estado del bloque Discos del Módulo 1 a "Completado y verificado" tras su implementación y verificación. |


---

## NOTA

Este documento es una versión preliminar y como tal es susceptible a modificaciones y precisiones adicionales.

---

>- Documento diseñado por Dédalo. 

>- Revisado y validado por Stapaher.