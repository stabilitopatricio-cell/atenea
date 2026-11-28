# Política de seguridad — Atenea

Este documento indica cómo reportar una vulnerabilidad de seguridad en Atenea y qué
puedes esperar del proceso.

---

## Cómo reportar una vulnerabilidad

**No abras un issue público para reportar una vulnerabilidad.** Los issues son
visibles para todo el mundo, y publicar un fallo de seguridad antes de que se corrija
expone a cualquiera que use el proyecto.

En su lugar, utiliza el **reporte privado de vulnerabilidades de GitHub**:

1. Ve a la pestaña **Security** del repositorio ([Security](https://github.com/stabilitopatricio-cell/atenea/security)).
2. Pulsa **Report a vulnerability**.
3. Rellena el formulario con los detalles.

El reporte es **privado**: solo tú y los mantenedores podéis verlo. GitHub crea un
**borrador de aviso de seguridad** (draft advisory) donde se puede discutir el fallo
y preparar la corrección antes de que nada sea público.

**Qué incluir en el reporte:**

- Descripción del fallo y su impacto potencial.
- Pasos para reproducirlo (versión de Windows, versión de Atenea, comando ejecutado).
- Si es posible, una prueba de concepto mínima.

---

## Versiones soportadas

| Versión | Soportada |
|---|---|
| `v0.1.x` (última publicada) | ✅ Sí |
| Versiones anteriores | ❌ No |

Atenea está en fase de desarrollo inicial (`v0.x.y`). La API y el comportamiento pueden
cambiar entre versiones menores. Solo la **última versión publicada** recibe
correcciones de seguridad.

---

## Qué puedes esperar

| Aspecto | Compromiso |
|---|---|
| **Acuse de recibo** | En un plazo razonable (laborable, dado que el proyecto se desarrolla a tiempo parcial) |
| **Evaluación** | Se analizará el reporte y se determinará si es una vulnerabilidad real |
| **Corrección** | Si se confirma, se preparará un parche en el aviso privado antes de publicarlo |
| **Crédito** | Se reconocerá tu contribución en el aviso público, salvo que prefieras permanecer en el anonimato |

**Nota honesta:** este es un proyecto de formación autodidacta, desarrollado a tiempo
parcial. No hay un equipo de seguridad dedicado ni un SLA formal. Se atenderá con la
mayor diligencia posible, pero los plazos pueden ser más lentos que en un proyecto
profesional.

---

## Alcance

Atenea es una herramienta de **solo lectura** en su estado actual: no modifica el
sistema, no borra archivos, no termina procesos. Las vulnerabilidades relevantes en
esta fase serían, por ejemplo:

- Exposición de información del sistema que debería ser privada.
- Fallos que provoquen un cierre inesperado (panic) ante entradas concretas.
- Dependencias con vulnerabilidades conocidas (gestionadas vía Dependabot).

**Fuera de alcance:** vulnerabilidades en Windows, en Go o en `gopsutil` que no sean
explotables a través de Atenea. Para esos casos, reporta directamente al proyecto
correspondiente.

---

## Divulgación responsable

Se agradece la divulgación coordinada: dar tiempo a corregir el fallo antes de hacerlo
público. GitHub gestiona este proceso a través del aviso privado, que permite acordar
una fecha de publicación una vez disponible la corrección.

---

> - Documento diseñado por Dédalo. 

> - Revisado y validado por Stapaher.