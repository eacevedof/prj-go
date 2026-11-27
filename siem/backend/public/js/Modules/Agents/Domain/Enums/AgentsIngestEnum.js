/**
 * A donde envia sus lotes el agente (siem-client): la ruta de ingesta del backend. La url completa la da la API
 * (endpoint_url, sale de APP_BASE_URL); si llega vacia, se monta con la origin del panel + INGEST_PATH.
 */
export const AgentsIngestEnum = Object.freeze({
    INGEST_PATH: "/api/v1/ingest-batches",
});
