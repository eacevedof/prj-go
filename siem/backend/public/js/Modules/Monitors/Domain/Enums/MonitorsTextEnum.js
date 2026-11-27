/**
 * Textos del camino feliz de la tabla y el modal de monitores (los ve una persona: en español). {0} lo rellena
 * TextFormatter.
 */
export const MonitorsTextEnum = Object.freeze({
    ALL_AGENTS: "todos los agentes",
    // filtros de la tabla de monitores
    FILTER_SCOPE_ANY: "Todos los ámbitos",
    FILTER_TYPE_ANY: "Todos los tipos",
    FILTER_ENABLED_ANY: "Activos e inactivos",
    FILTER_ENABLED_YES: "Activos",
    FILTER_ENABLED_NO: "Inactivos",
    FILTER_NO_MATCHES: "Ningún monitor cumple los filtros.",
    // primera opcion del desplegable "Proyecto" del alta para todos cuando no hay uno obvio (no se autoselecciona)
    PICK_PROJECT: "— elige proyecto —",
    FORM_TITLE_CREATE: "Crear monitor",
    FORM_TITLE_CREATE_IN_AGENT: "Crear monitor en {0}",
    FORM_TITLE_CREATE_FOR_ALL_AGENTS: "Crear monitor para todos los agentes",
    FORM_TITLE_UPDATE: "Editar monitor {0}",
    SUBMIT_CREATE: "Crear monitor",
    SUBMIT_UPDATE: "Guardar cambios",
    MONITOR_CREATED: "Monitor {0} creado: los agentes lo aplican en su siguiente sincronización (≤ 1 min).",
    MONITOR_UPDATED: "Monitor {0} guardado.",
    // pantalla Monitores (#/monitors): todos los proyectos
    ALL_LIST_EMPTY: "Sin monitores en ningún proyecto. Crea uno desde «Crear monitor» o desde la fila de un agente.",
    COUNT_ALL: "({0})",
    COUNT_FILTERED: "({0} de {1})",
    ENABLED_YES: "sí",
    ENABLED_NO: "no",
    EVERY_PASS: "cada pasada",
    INTERVAL_SECONDS: "{0} s",
    // config de infra_versions en la tabla
    INFRA_DOCKER: "contenedores",
    INFRA_NATIVE: "servicios nativos",
    INFRA_NOTHING: "nada (sin contenedores ni nativos)",
    // botones de icono de la fila (title y texto para lectores de pantalla)
    ACTION_EDIT: "Editar",
    ACTION_ENABLE: "Activar",
    ACTION_DISABLE: "Desactivar",
    ACTION_DELETE: "Borrar",
    // cabeceras de la pantalla Monitores
    COLUMN_MONITOR: "Monitor",
    COLUMN_PROJECT: "Proyecto",
    COLUMN_SCOPE: "Ámbito",
    COLUMN_TYPE: "Tipo",
    COLUMN_ENABLED: "Activo",
    COLUMN_INTERVAL: "Cada",
    COLUMN_ACTIONS: "Acciones",
    OPEN_PROJECT: "Ver en su proyecto",
    // tabla de monitores del detalle de un proyecto
    LIST_EMPTY: "Sin monitores. Créalo desde la fila de un agente («Crear monitor») o para todos con el botón de arriba: los agentes lo aplican solos en menos de un minuto.",
    COLUMN_UUID: "UUID",
    COLUMN_NAME: "Nombre",
    COLUMN_THRESHOLDS: "Umbrales",
    COLUMN_LAST_VALUE: "Último valor",
    // primera opcion del desplegable de gravedad del modal (vacia = la decide el backend)
    SEVERITY_FROM_BACKEND: "la que deduzca el backend",
    // config de cada tipo en la tabla; {0} lo rellena TextFormatter
    CONFIG_INTERFACE: "interfaz {0}",
    CONFIG_ALL_INTERFACES: "todas las interfaces",
    CONFIG_RECURSIVE: " (recursivo)",
    CONFIG_WITH_LOOPBACK: "con loopback",
    CONFIG_WITHOUT_LOOPBACK: "sin loopback",
    CONFIG_IGNORE_PROCESSES: "ignora {0}",
    CONFIG_IGNORE_PORTS: "puertos {0}",
    // umbrales en la tabla: {0} = valor, {1} = unidad
    NO_THRESHOLD: "sin umbral",
    WARNING_THRESHOLD: "warning ≥ {0} {1}",
    CRITICAL_THRESHOLD: "critical ≥ {0} {1}",
    NO_STATES: "aún sin datos",
    // confirmacion de borrado en la fila
    CONFIRM_DELETE: "¿Borrar?",
    CONFIRM_DELETE_YES: "Sí, borrar",
    CONFIRM_CANCEL: "Cancelar",
});
