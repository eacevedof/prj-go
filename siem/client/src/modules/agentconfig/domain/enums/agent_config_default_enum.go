package enums

// AgentConfigDefaultEnum los valores por defecto de siem-client.json (un 0 / "" en el fichero = este valor) y el
// intervalo de un monitor remoto que no lo trae.
var AgentConfigDefaultEnum = struct {
    COLLECT_INTERVAL_SECONDS   int
    SEND_INTERVAL_SECONDS      int
    HEARTBEAT_INTERVAL_SECONDS int
    MAX_EVENTS_PER_BATCH       int
    MAX_SPOOL_BATCHES          int
    WATCHER_PATTERN            string
    COMMAND_INTERVAL_SECONDS   int
    COMMAND_TIMEOUT_SECONDS    int

    // bloque docker
    DOCKER_SOCKET_PATH                  string
    DOCKER_STATS_INTERVAL_SECONDS       int
    DOCKER_LOGS_MAX_LINES_PER_CONTAINER int
    DOCKER_LOGS_INCLUDE_PATTERN         string

    // config remota
    MONITOR_INTERVAL_SECONDS int
}{
    COLLECT_INTERVAL_SECONDS:   5,
    SEND_INTERVAL_SECONDS:      10,
    HEARTBEAT_INTERVAL_SECONDS: 30,
    MAX_EVENTS_PER_BATCH:       500,
    MAX_SPOOL_BATCHES:          5000,
    WATCHER_PATTERN:            "*",
    COMMAND_INTERVAL_SECONDS:   60,
    COMMAND_TIMEOUT_SECONDS:    30,

    DOCKER_SOCKET_PATH:                  "/var/run/docker.sock",
    DOCKER_STATS_INTERVAL_SECONDS:       60,
    DOCKER_LOGS_MAX_LINES_PER_CONTAINER: 200,
    DOCKER_LOGS_INCLUDE_PATTERN:         "*",

    MONITOR_INTERVAL_SECONDS: 60,
}
