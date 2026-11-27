package enums

// AgentConfigLimitEnum los rangos que admite AgentConfigValidator (ambos extremos incluidos).
var AgentConfigLimitEnum = struct {
    // collect_interval_seconds, send_interval_seconds y el maximo de heartbeat_interval_seconds
    MIN_INTERVAL_SECONDS           int
    MAX_INTERVAL_SECONDS           int
    MIN_HEARTBEAT_INTERVAL_SECONDS int
    // el backend admite hasta 2000 eventos por lote
    MIN_EVENTS_PER_BATCH int
    MAX_EVENTS_PER_BATCH int
    MIN_SPOOL_BATCHES    int
    MAX_SPOOL_BATCHES    int

    MIN_COMMAND_INTERVAL_SECONDS int
    MAX_COMMAND_INTERVAL_SECONDS int
    MIN_COMMAND_TIMEOUT_SECONDS  int
    MAX_COMMAND_TIMEOUT_SECONDS  int

    MIN_DOCKER_STATS_INTERVAL_SECONDS       int
    MAX_DOCKER_STATS_INTERVAL_SECONDS       int
    MIN_DOCKER_LOGS_MAX_LINES_PER_CONTAINER int
    MAX_DOCKER_LOGS_MAX_LINES_PER_CONTAINER int
}{
    MIN_INTERVAL_SECONDS:           1,
    MAX_INTERVAL_SECONDS:           3600,
    MIN_HEARTBEAT_INTERVAL_SECONDS: 5,
    MIN_EVENTS_PER_BATCH:           1,
    MAX_EVENTS_PER_BATCH:           2000,
    MIN_SPOOL_BATCHES:              10,
    MAX_SPOOL_BATCHES:              100000,

    MIN_COMMAND_INTERVAL_SECONDS: 5,
    MAX_COMMAND_INTERVAL_SECONDS: 86400,
    MIN_COMMAND_TIMEOUT_SECONDS:  1,
    MAX_COMMAND_TIMEOUT_SECONDS:  600,

    MIN_DOCKER_STATS_INTERVAL_SECONDS:       10,
    MAX_DOCKER_STATS_INTERVAL_SECONDS:       3600,
    MIN_DOCKER_LOGS_MAX_LINES_PER_CONTAINER: 1,
    MAX_DOCKER_LOGS_MAX_LINES_PER_CONTAINER: 5000,
}

// AgentConfigPatternEnum lo que no es un rango: el formato de un nombre (regex: la compilan AgentConfigValidator y
// RemoteMonitorsMerger en su GetInstance), el nombre de prueba con el que se valida un glob y los esquemas de url.
var AgentConfigPatternEnum = struct {
    NAME                 string
    GLOB_PROBE           string
    ABSOLUTE_PATH_PREFIX string
    HTTP_SCHEME          string
    HTTPS_SCHEME         string
}{
    NAME:                 `^[A-Za-z0-9._-]{1,100}$`,
    GLOB_PROBE:           "probe",
    ABSOLUTE_PATH_PREFIX: "/",
    HTTP_SCHEME:          "http",
    HTTPS_SCHEME:         "https",
}
