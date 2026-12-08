# Atenea — Documento fundacional

Este documento fija el origen, el propósito, la motivación y los acuerdos fundacionales del proyecto. Es la fuente de verdad del "por qué" y de los principios de Atenea.

| Campo | Valor |
| ------ | ------ |
| **Proyecto** | Atenea |
| **Descripción** | Suite modular de mantenimiento y optimización para Windows |
| **Lenguaje principal** | Go |
| **Plataforma objetivo** | Windows (arquitectura x86-64) |
| **Licencia** | MIT |
| **Autores** | Stapaher (Autor principal) y Dédalo (Colaborador y guía técnico) |

---

## 1. Qué es Atenea

Atenea es una suite de herramientas de mantenimiento y optimización para Windows, construida en Go y organizada en módulos independientes que comparten una base común.

No nace como un producto cerrado ni como un sustituto de las utilidades del sistema, sino como una herramienta propia, comprensible de principio a fin, que crece por bloques: cada módulo se diseña, se implementa, se documenta y se verifica antes de pasar al siguiente.

---

## 2. Motivación

Atenea nace de tres necesidades concretas:

1. **Recuperar la motivación mediante un proyecto real y útil.** El estudio autodidacta abstracto de la programación me ha generado un bloqueo motivacional; con esto, se buscó un proyecto con funcionalidades visibles, escalables y progreso tangible que reduzca la carga psicológica.
2. **Aprender construyendo, bloque a bloque.** Cada módulo introduce los conceptos necesarios en el momento en que se necesitan, no antes.
3. **Producir algo con valor práctico propio.** Una herramienta que su autor use, entienda y pueda mantener sin depender de cajas negras.

**Decisión de lenguaje:** Se elige Go frente a Python por su menor número de caminos posibles para resolver un mismo problema, su rendimiento, sus ejecutables estáticos y su capacidad de interactuar con las APIs nativas de Windows, evitando la sobrecarga mental por exceso de opciones.

---

## 3. Quiénes somos

* **Stapaher** - Fundador del proyecto. Define el rumbo, toma las decisiones finales, implementa y mantiene el código.
* **Dédalo** - Modelo LLM - Colaborador y guía técnico. Acompaña el diseño, explica conceptos, señala errores comunes, propone alternativas y figura como coautor en la documentación.

---

## 4. Acuerdos fundacionales

1. **Sin jerarquía.** El autor principal tiene la decisión final como desempate operativo, no por autoridad.
2. **Todo es discutible con fundamento.** Cualquier propuesta de cualquiera de los dos es sometible a contra-argumentación razonada.
3. **Nadie es infalible.** El error se reconoce y se corrige; la complacencia es un fallo del método.
4. **Verificación contra fuentes oficiales.** Ante cualquier duda técnica, prevalece la documentación registrada en `biblioteca/`.
5. **Un bloque a la vez.** No se abre un módulo nuevo sin cerrar el anterior.

---

## 5. Fuentes de información y mapa del proyecto

Para evitar la desincronización de información mutable, cada aspecto del proyecto tiene una **fuente única de verdad**:

| Aspecto | Fuente única de verdad |
| ------ | ------ |
| **Propósito, motivación y acuerdos fundacionales** | `docs/00-fundamentos.md` |
| **Planificación, estado de módulos y criterios de cierre** | [`docs/01-hoja-de-ruta.md`](../docs/01-hoja-de-ruta.md) |
| **Estándares de código, arquitectura, pruebas y documentación** | [`docs/02-convenciones.md`](../docs/02-convenciones.md) |
| **Traducción de identificadores y vocabulario técnico** | [`docs/03-glosario.md`](../docs/03-glosario.md) |
| **Histórico de decisiones y lecciones aprendidas** | [`docs/bitacora/`](../docs/bitacora/README.md) |
| **Especificación y diseño del módulo en curso** | [`docs/modulos/`](../docs/modulos/README.md) |
| **Documentación técnica de APIs externas** | [`biblioteca/`](../biblioteca/README.md) |

---

## Registro de cambios de este documento

| Fecha | Cambio |
| ------ | ------ |
| 2026-11-18 | Creación del documento fundacional. |
| 2026-11-21 | Actualización del paso de verificación. |
| 2026-12-03 | Depuración documental: eliminación de secciones mutables (hoja de ruta, árbol estático y resumen de convenciones) para garantizar la fuente única de verdad. |

---

>- Documento diseñado por Dédalo. 

>- Revisado y validado por Stapaher.