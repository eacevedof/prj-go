/**
 * Claves de la API de eventos: filtros de GET /api/v1/events, /histogram y /facets (y del hash #/events?...) y sus
 * respuestas. Los campos filtrables (incluir: campo=a,b · excluir: not_campo=a,b) estan en EventFilterFieldEnum.
 */
export const EventsKeyEnum = Object.freeze({
    FROM: "from",
    TO: "to",
    SEARCH: "search",
    PAGE: "page",
    PAGE_SIZE: "page_size",
    NOT_PREFIX: "not_",

    // solo del hash (el front los traduce): rango relativo y auto-refresco
    RANGE: "range",
    REFRESH: "refresh",
    // columnas elegidas del listado, en su orden (columns=source_name,attributes.product); sin ellas, las de siempre
    COLUMNS: "columns",

    EVENTS: "events",
    HAS_MORE: "has_more",
    BUCKET_SECONDS: "bucket_seconds",
    BUCKETS: "buckets",
    // un tramo del histograma: su inicio (UTC) y el total; el resto de claves son las gravedades (EventSeverityEnum)
    BUCKET_AT: "bucket_at",
    TOTAL: "total",
    FACETS: "facets",

    // un evento de GET /api/v1/events
    EVENT_ID: "event_id",
    OCCURRED_AT: "occurred_at",
    RECEIVED_AT: "received_at",
    SEVERITY: "severity",
    EVENT_TYPE: "event_type",
    SOURCE_TYPE: "source_type",
    SOURCE_NAME: "source_name",
    PROJECT_UUID: "project_uuid",
    PROJECT_NAME: "project_name",
    AGENT_UUID: "agent_uuid",
    AGENT_NAME: "agent_name",
    FILE_PATH: "file_path",
    EXIT_CODE: "exit_code",
    DURATION_MS: "duration_ms",
    MESSAGE: "message",
    ATTRIBUTES: "attributes",
});
