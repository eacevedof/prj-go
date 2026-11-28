import { AgentStatusEnum } from "/js/Modules/Agents/Domain/Enums/AgentStatusEnum.js";

/**
 * Textos del camino feliz de la tabla y el formulario de agentes (los ve una persona: en español). {0} lo rellena
 * TextFormatter.
 */
export const AgentsTextEnum = Object.freeze({
    FORM_TITLE_CREATE: "Crear agente",
    // primera opcion del desplegable "Proyecto" del alta cuando no hay uno obvio (no se autoselecciona)
    PICK_PROJECT: "— elige proyecto —",
    FORM_TITLE_UPDATE: "Editar agente #{0}",
    SUBMIT_CREATE: "Crear agente",
    SUBMIT_UPDATE: "Guardar cambios",
    AGENT_UPDATED: "Agente \"{0}\" guardado.",
    AGENT_DELETED: "Agente \"{0}\" borrado, con sus fuentes y eventos: su token ya no vale.",
    LIST_EMPTY: "Sin agentes. Da de alta el primero con \"Crear agente\": te dará el token para instalarlo.",
    LIST_NO_MATCHES: "Ningún agente cumple los filtros.",
    COUNT_ALL: "({0})",
    COUNT_FILTERED: "({0} de {1})",
    STATUS_ALL: "Todos",
    // estado de cada agente en el filtro
    STATUS_LABELS: Object.freeze({
        [AgentStatusEnum.ONLINE]: "online",
        [AgentStatusEnum.OFFLINE]: "offline",
        [AgentStatusEnum.NEVER_SEEN]: "nunca visto",
        [AgentStatusEnum.DISABLED]: "desactivado",
    }),
    HOST_UNKNOWN: "host sin informar",
    // fila de agente: donde esta instalado (lo informa el siem-client desde la 0.4.0)
    HOST_LABEL: "host",
    CLIENT_PATH_LABEL: "instalado en",
    // mismo dato en la ficha de la fila desplegada (etiqueta de <dt>, con mayuscula)
    CLIENT_PATH_FACT: "Instalado en",
    CLIENT_PATH_UNKNOWN: "ruta sin informar",
    NEVER_SEEN: "nunca",
    NO_SOURCES: "Aún no ha enviado eventos.",
    SHOW_DETAIL: "Ver detalle",
    HIDE_DETAIL: "Ocultar detalle",
    EDIT: "Editar",
    CREATE_MONITOR: "Crear monitor",
    DELETE: "Borrar",
    EVENTS: "eventos",
    CONFIRM_DELETE: "¿Borrar con sus fuentes y eventos? Su token deja de valer.",
    CONFIRM_DELETE_YES: "Sí, borrar",
    // "no" de las dos confirmaciones de la fila (borrar y renovar token)
    CONFIRM_CANCEL: "Cancelar",
    // el token no se recupera (en BD solo queda su hash): se renueva
    RENEW_TOKEN: "Renovar token",
    CONFIRM_RENEW_TOKEN: "¿Token nuevo? El actual deja de valer: habrá que poner el nuevo en el .env del servidor.",
    CONFIRM_RENEW_TOKEN_YES: "Sí, renovar",
    TOKEN_RENEWED: "Token de \"{0}\" renovado: cópialo ahora, no se vuelve a mostrar. El anterior ya no vale.",
    // cabecera del bloque del token (formulario de agente): {0} = nombre del agente
    TOKEN_CREATED_HEADLINE: "Agente {0} creado.",
    TOKEN_RENEWED_HEADLINE: "Token de {0} renovado:",
    TOKEN_RENEWED_PREVIOUS_INVALID: "el anterior ya no vale.",
    // pantalla Agentes (#/agents): todos los proyectos
    ALL_LIST_EMPTY: "Sin agentes en ningún proyecto. Crea uno desde «Crear agente» o desde Descargas.",
    OPEN_PROJECT: "Ver en su proyecto",
    // cabeceras de la pantalla Agentes
    COLUMN_AGENT: "Agente",
    COLUMN_PROJECT: "Proyecto",
    COLUMN_STATUS: "Estado",
    COLUMN_HOST: "Host",
    COLUMN_CLIENT: "Cliente",
    COLUMN_LAST_SEEN: "Último latido",
    COLUMN_ERRORS_24H: "Errores 24 h",
    COLUMN_CRITICALS_24H: "Críticos 24 h",
    COLUMN_ACTIONS: "Acciones",
    // ficha de la fila desplegada (etiquetas de <dt>); {0} lo rellena TextFormatter
    FACT_LAST_SEEN: "Último latido (UTC)",
    FACT_HEARTBEAT: "Latido esperado",
    HEARTBEAT_EVERY: "cada {0} s",
    FACT_HOST: "Host",
    FACT_CLIENT: "Cliente",
    CLIENT_VERSION_UNKNOWN: "?",
    FACT_24H: "24 h",
    EVENTS_COUNT: "{0} eventos",
    // cabeceras de la tabla de fuentes de la fila desplegada
    SOURCE_COLUMN_TYPE: "Tipo",
    SOURCE_COLUMN_SOURCE: "Fuente",
    SOURCE_COLUMN_EVENTS: "Eventos",
    SOURCE_COLUMN_LAST: "Último (UTC)",
    SOURCE_COLUMN_SEVERITY: "Gravedad",
    SOURCE_COLUMN_EXIT: "Exit",
    SOURCE_COLUMN_MESSAGE: "Último mensaje",
});
