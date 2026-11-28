package enums

// RemoteConfigPathEnum como se saca la url de la config remota de la de ingesta (APP_SIEM_ENDPOINT_URL): se cambia el
// final /ingest-batches por /agent-config (o, si no acaba asi, su ultimo tramo).
var RemoteConfigPathEnum = struct {
    INGEST_PATH_SUFFIX       string
    AGENT_CONFIG_PATH_SUFFIX string
    PATH_SEPARATOR           string
    SCHEME_SEPARATOR         string
}{
    INGEST_PATH_SUFFIX:       "/ingest-batches",
    AGENT_CONFIG_PATH_SUFFIX: "/agent-config",
    PATH_SEPARATOR:           "/",
    SCHEME_SEPARATOR:         "://",
}
