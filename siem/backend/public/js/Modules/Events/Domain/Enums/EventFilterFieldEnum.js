import { EventsHashKeyEnum } from "/js/Modules/Shared/Domain/Enums/EventsHashKeyEnum.js";

import { EventsKeyEnum } from "/js/Modules/Events/Domain/Enums/EventsKeyEnum.js";

/**
 * Campos por los que la API deja filtrar eventos (incluir y excluir, varios valores con coma).
 */
export const EventFilterFieldEnum = Object.freeze({
    PROJECT_UUID: EventsHashKeyEnum.PROJECT_UUID,
    AGENT_UUID: EventsHashKeyEnum.AGENT_UUID,
    SEVERITY: "severity",
    EVENT_TYPE: "event_type",
    SOURCE_TYPE: "source_type",
    SOURCE_NAME: EventsHashKeyEnum.SOURCE_NAME,
    // attributes.monitor_uuid: solo los eventos de un monitor (host_metric, log_pattern)
    MONITOR_UUID: "monitor_uuid",
});

export const EVENT_FILTER_FIELDS = Object.freeze(Object.values(EventFilterFieldEnum));

// como se llama cada campo en las pastillas de filtro
export const EVENT_FILTER_FIELD_LABELS = Object.freeze({
    [EventFilterFieldEnum.PROJECT_UUID]: "proyecto",
    [EventFilterFieldEnum.AGENT_UUID]: "agente",
    [EventFilterFieldEnum.SEVERITY]: "gravedad",
    [EventFilterFieldEnum.EVENT_TYPE]: "tipo",
    [EventFilterFieldEnum.SOURCE_TYPE]: "tipo de fuente",
    [EventFilterFieldEnum.SOURCE_NAME]: "fuente",
    [EventFilterFieldEnum.MONITOR_UUID]: "monitor",
});

/**
 * Facetas de GET /api/v1/events/facets, en el orden del panel lateral: su titulo y el campo por el que filtran. Las
 * de nombre (agent_name, project_name) filtran por el uuid: el valor de la faceta es el nombre.
 */
export const EVENT_FACETS = Object.freeze([
    { facet: EventsKeyEnum.SEVERITY, label: "Gravedad", filterField: EventFilterFieldEnum.SEVERITY, isName: false },
    { facet: EventsKeyEnum.EVENT_TYPE, label: "Tipo de evento", filterField: EventFilterFieldEnum.EVENT_TYPE, isName: false },
    { facet: EventsKeyEnum.SOURCE_TYPE, label: "Tipo de fuente", filterField: EventFilterFieldEnum.SOURCE_TYPE, isName: false },
    { facet: EventsKeyEnum.SOURCE_NAME, label: "Fuente", filterField: EventFilterFieldEnum.SOURCE_NAME, isName: false },
    { facet: EventsKeyEnum.AGENT_NAME, label: "Agente", filterField: EventFilterFieldEnum.AGENT_UUID, isName: true },
    { facet: EventsKeyEnum.PROJECT_NAME, label: "Proyecto", filterField: EventFilterFieldEnum.PROJECT_UUID, isName: true },
]);
