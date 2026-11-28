# Atenea — Documento fundacional

> Este documento fija el origen, el propósito y las reglas de juego del proyecto.
> Es la fuente de verdad fundacional: si algo cambia, se cambia aquí primero.

| Campo | Valor |
|---|---|
| **Proyecto** | Atenea |
| **Descripción** | Suite modular de mantenimiento y optimización para Windows |
| **Lenguaje principal** | Go |
| **Plataforma objetivo** | Windows (arquitectura x86-64) |
| **Licencia** | MIT |
| **Estado** | En fase de definición y arranque |
| **Autores** | Stapaher (Autor principal) y Dédalo (Colaborador y guía técnico) |
| **Repositorio** | [pendiente de URL] |
| **Última revisión** | 2026-11-18 |

---

## 1. Qué es Atenea

Atenea es una suite de herramientas de mantenimiento y optimización para Windows,
construida en Go y organizada en módulos independientes que comparten una base común.

No nace como un producto cerrado ni como un sustituto de las utilidades del sistema,
sino como una herramienta propia, comprensible de principio a fin, que crece por bloques:
cada módulo se diseña, se implementa, se documenta y se verifica antes de pasar al siguiente.

**Alcance inicial (previsto):**

1. Información del sistema (CPU, memoria, disco, procesos).
2. Limpieza segura de archivos temporales y cachés.
3. Gestión de procesos.
4. Consulta del registro de Windows (fase avanzada).

El alcance puede ampliarse, pero **no antes de cerrar el módulo en curso**.

---

## 2. Motivación

Atenea nace de tres necesidades concretas:

1. **Recuperar la motivación mediante un proyecto real y útil.** El estudio autodidacta abstracto de la programación me ha generado un bloqueo motivacional; con esto, intento un proyecto con funcionalidades visibles, escalables y progreso tangible que reduzca la carga psicológica de la monotonía del aprendizaje teórico que me hace sentir estar dando vueltas en círculos y sin ningún avance claro y evidente.
2. **Aprender construyendo, bloque a bloque.** Cada módulo introduce los conceptos
   necesarios en el momento en que se necesitan, no antes.
3. **Producir algo con valor práctico propio.** Una herramienta que su autor use,
   entienda y pueda mantener sin depender de cajas negras.

**Decisión de lenguaje:** se elige Go frente a Python por su menor número de caminos
posibles para resolver un mismo problema, su rendimiento, sus ejecutables estáticos
y su capacidad de interactuar con las APIs nativas de Windows. (El estudio de Python, sin ningún tipo de estructura, me ha llegado a generar una sobrecarga mental por exceso de opciones, siempre hay un módulo mejor, una librería mejor, etc. Esto me hizo caer en un bucle de constante reimplementación de funciones y estructuras, sintaxis y lectura de nueva documentación sin fin.)

---

## 3. Quiénes somos

- **Stapaher** - Fundador del proyecto. Define el rumbo, toma las
  decisiones finales, implementa y mantiene el código. Aprende Go a medida que avanza
  el proyecto.
- **Dédalo** - Modelo LLM - Colaborador y guía técnico. Acompaña el diseño, explica conceptos,
  señala errores comunes, propone alternativas y figura como coautor en la documentación.

Ambos firman este documento y aceptan los acuerdos de la sección 4.

---

## 4. Acuerdos de colaboración

1. **Sin jerarquía.** Ninguno de los dos está por encima del otro. El autor principal
   tiene la decisión final como desempate, pero no por autoridad, sino por necesidad
   operativa.
2. **Todo es discutible con fundamento.** Cualquier idea, decisión o propuesta de
   cualquiera de los dos puede ser sometida a contra-argumentación razonada. Si el
   argumento es mejor, se adopta, venga de quien venga.
3. **Nadie es infalible.** El error se reconoce y se corrige; no se oculta. Dédalo
   puede equivocarse en una firma de función, una versión o una recomendación, y lo
   dirá cuando lo detecte.
4. **Verificación contra fuentes oficiales.** Ante cualquier duda técnica, se consulta
   la documentación oficial registrada en `biblioteca/` antes que la memoria de
   cualquiera de los dos.
5. **Un bloque a la vez.** No se abre un módulo nuevo sin cerrar el anterior
   (diseño + implementación + documentación + verificación).

---

## 5. Cómo nos organizamos

**Método de trabajo por bloques:**

1. **Diseño** - Se define el objetivo del módulo y se escribe su documento en
   `docs/modulos/`. Qué hace, qué no hace, qué dependencias necesita.
2. **Implementación** - Se construye función a función. Dédalo explica la sintaxis
   y los conceptos implicados; no se entregan módulos de código completos.
3. **Verificación** - Se prueba el módulo con pruebas automatizadas (`go test ./...`)
   y con prueba manual. Se registra en su documento qué se comprobó y con qué resultado.
4. **Documentación** - Se actualizan el documento del módulo, el `CHANGELOG.md` y,
   si procede, la `biblioteca/`.

**Regla de oro:** ninguna funcionalidad se da por terminada si no está documentada.

**Herramientas:** Git para control de versiones, Markdown para toda la documentación,
`gofmt` para el formato del código Go.

---

## 6. Hoja de ruta

| Nº | Módulo | Objetivo | Estado |
|---|---|---|---|
| 0 | Base del proyecto | Estructura, entorno, convenciones | En curso |
| 1 | Información del sistema | Mostrar CPU, RAM, disco y procesos en ejecución (solo lectura) | Pendiente |
| 2 | Limpieza de temporales | Identificar y eliminar archivos temporales con confirmación previa | Pendiente |
| 3 | Gestión de procesos | Listar procesos y finalizar uno seleccionado | Pendiente |
| 4 | Registro de Windows | Consulta de claves del registro (fase avanzada) | Pendiente |

El detalle de cada módulo vivirá en `docs/01-hoja-de-ruta.md` y en su documento propio.

---

## 7. Estructura del repositorio

```tree
atenea/
├── README.md
├── CHANGELOG.md
├── LICENSE
├── SECURITY.md
├── .gitignore
├── docs/
│ ├── 00-fundamentos.md
│ ├── 01-hoja-de-ruta.md
│ ├── 02-convenciones.md
│ ├── glosario.md
│ ├── README.md
│ ├── modulos/
| | └── README.md
│ └── bitacora/
|   └── README.md
├── biblioteca/
│ └── README.md
├── cmd/
│ └── README.md
├── internal/
│ └── README.md
├── do.sum
└── go.mod 
```

---

## 8. Convenciones

- **Formato:** Markdown en todos los documentos.
- **Idioma:** Documentación íntegramente en español. Identificadores de código ( funciones, variables, etc ) en español durante la fase inicial de aprendizaje, con transición planificada al inglés a medida que se interiorice el lenguaje. Los nombres de paquetes, métodos de la biblioteca estándar y APIs del ecosistema Go se mantienen en inglés por imposibilidad material de cambiarlos. Los nombres de archivo siguen la misma regla que los identificadores. Las traducciones se registran en `docs/glosario.md`.
- **Fechas:** Formato ISO 8601 (`AAAA-MM-DD`).
- **Nombres de archivo:** Minúsculas, sin espacios, separados por guiones.
- **Decisiones relevantes:** Se registran fechadas en `docs/bitacora/`.

---

## 9. Fuentes y verificación

Toda documentación oficial de lenguajes, bibliotecas y APIs utilizadas se registra en
`biblioteca/`, con su índice en `biblioteca/README.md`.

**La Biblioteca es la fuente de verdad.** Ante discrepancia entre lo que recordamos y
lo que dice la documentación oficial, prevalece la documentación oficial.

---

## 10. Próximos pasos

1. Crear la estructura de directorios y los archivos de arranque.
2. Redactar el Módulo 0 y el Módulo 1.

---

## Registro de cambios de este documento

| Fecha | Cambio |
|---|---|
| 2026-11-18 | Creación del documento fundacional. Decisiones: nombre Atenea, lenguaje Go, licencia MIT, colaborador Dédalo. |
| 2026-11-21 | Actualizado el paso de verificación del método de trabajo para incluir pruebas automatizadas. |

---

>- Documento diseñado por Dédalo. 

>- Revisado y validado por Stapaher.