package enums

// IngestKeyEnum claves del contrato de POST /api/v1/ingest-batches (lo que manda el siem-client) y de las
// respuestas de la cola.
var IngestKeyEnum = struct {
    BATCH_UUID     string
    AGENT          string
    HOST_NAME      string
    HOST_OS        string
    CLIENT_VERSION string
    CLIENT_PATH    string
    EVENTS         string

    QUEUED_EVENTS string
    IS_DUPLICATE  string

    // ./console ingest-queue-process
    MAX_BATCHES       string
    PROCESSED_BATCHES string
    FAILED_BATCHES    string
    INSERTED_EVENTS   string
    SKIPPED_EVENTS    string

    // columnas internas de ingest_queue
    ID          string
    AGENT_ID    string
    PROJECT_ID  string
    PAYLOAD     string
    ATTEMPTS    string
    RECEIVED_AT string
}{
    BATCH_UUID:     "batch_uuid",
    AGENT:          "agent",
    HOST_NAME:      "host_name",
    HOST_OS:        "host_os",
    CLIENT_VERSION: "client_version",
    CLIENT_PATH:    "client_path",
    EVENTS:         "events",

    QUEUED_EVENTS: "queued_events",
    IS_DUPLICATE:  "is_duplicate",

    MAX_BATCHES:       "max_batches",
    PROCESSED_BATCHES: "processed_batches",
    FAILED_BATCHES:    "failed_batches",
    INSERTED_EVENTS:   "inserted_events",
    SKIPPED_EVENTS:    "skipped_events",

    ID:          "id",
    AGENT_ID:    "agent_id",
    PROJECT_ID:  "project_id",
    PAYLOAD:     "payload",
    ATTEMPTS:    "attempts",
    RECEIVED_AT: "received_at",
}

// IngestFormatEnum formatos de ingest: el separador de la clave tipo|nombre con la que ProcessIngestQueueService
// resuelve cada source una vez por lote, y los eventos de un lote cuyo "events" no era un array (se rechaza con 400).
var IngestFormatEnum = struct {
    SOURCE_KEY_SEPARATOR string
    EMPTY_EVENTS_JSON    string
}{
    SOURCE_KEY_SEPARATOR: "|",
    EMPTY_EVENTS_JSON:    "[]",
}
