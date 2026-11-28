/**
 * Rutas de la API REST del backend que pide el front (las monta cada *HttpRepository con sus segmentos y uuids).
 */
export const ApiPathEnum = Object.freeze({
    DASHBOARD: "/api/v1/dashboard",
    PROJECTS: "/api/v1/projects",
    AGENTS: "/api/v1/agents",
    MONITORS: "/api/v1/monitors",
    CVES: "/api/v1/cves",
    EVENTS: "/api/v1/events",
    EVENTS_HISTOGRAM: "/api/v1/events/histogram",
    EVENTS_FACETS: "/api/v1/events/facets",
    EVENTS_FILTER_OPTIONS: "/api/v1/events/filter-options",
    DOWNLOADS: "/api/v1/downloads",
    // la del agente (siem-client), no la del panel: el front solo la ensena en las instrucciones de instalacion
    INGEST_BATCHES: "/api/v1/ingest-batches",
});
