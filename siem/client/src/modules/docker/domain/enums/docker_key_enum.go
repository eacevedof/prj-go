package enums

// DockerEventTypeEnum los tipos de evento de Docker que entiende el backend (EventTypeEnum de siem-backend).
var DockerEventTypeEnum = struct {
    DOCKER_STATE string
    DOCKER_STATS string
    DOCKER_EVENT string
    DOCKER_LOG   string
}{
    DOCKER_STATE: "docker_state",
    DOCKER_STATS: "docker_stats",
    DOCKER_EVENT: "docker_event",
    DOCKER_LOG:   "docker_log",
}

// DockerAttributeEnum claves de attributes de los eventos de Docker. status, health, exit_code, is_oom_killed,
// change_kind, cpu_percent, memory_percent y action las usa el backend para decidir la gravedad.
var DockerAttributeEnum = struct {
    CONTAINER_ID    string
    IMAGE           string
    CHANGE_KIND     string
    STATUS          string
    PREVIOUS_STATUS string
    HEALTH          string
    PREVIOUS_HEALTH string
    EXIT_CODE       string
    IS_OOM_KILLED   string
    RESTART_COUNT   string

    CPU_PERCENT        string
    MEMORY_USAGE_BYTES string
    MEMORY_LIMIT_BYTES string
    MEMORY_PERCENT     string
    NET_RX_BYTES       string
    NET_TX_BYTES       string

    TYPE     string
    ACTION   string
    ACTOR_ID string
    NAME     string
    SIGNAL   string
}{
    CONTAINER_ID:    "container_id",
    IMAGE:           "image",
    CHANGE_KIND:     "change_kind",
    STATUS:          "status",
    PREVIOUS_STATUS: "previous_status",
    HEALTH:          "health",
    PREVIOUS_HEALTH: "previous_health",
    EXIT_CODE:       "exit_code",
    IS_OOM_KILLED:   "is_oom_killed",
    RESTART_COUNT:   "restart_count",

    CPU_PERCENT:        "cpu_percent",
    MEMORY_USAGE_BYTES: "memory_usage_bytes",
    MEMORY_LIMIT_BYTES: "memory_limit_bytes",
    MEMORY_PERCENT:     "memory_percent",
    NET_RX_BYTES:       "net_rx_bytes",
    NET_TX_BYTES:       "net_tx_bytes",

    TYPE:     "type",
    ACTION:   "action",
    ACTOR_ID: "actor_id",
    NAME:     "name",
    SIGNAL:   "signal",
}

// ContainerChangeKindEnum que le ha pasado a un contenedor entre dos pasadas.
var ContainerChangeKindEnum = struct {
    // primera pasada del agente: el estado de partida de cada contenedor
    FIRST_SEEN     string
    APPEARED       string
    STATUS_CHANGED string
    // mismo estado pero con mas reinicios: se cayo y la restart policy lo levanto entre dos pasadas
    RESTARTED      string
    HEALTH_CHANGED string
    REMOVED        string
}{
    FIRST_SEEN:     "first_seen",
    APPEARED:       "appeared",
    STATUS_CHANGED: "status_changed",
    RESTARTED:      "restarted",
    HEALTH_CHANGED: "health_changed",
    REMOVED:        "removed",
}

// ContainerStatusEnum los State.Status de Docker que importan aqui (+ removed, que pone el agente).
var ContainerStatusEnum = struct {
    RUNNING string
    EXITED  string
    REMOVED string
}{
    RUNNING: "running",
    EXITED:  "exited",
    REMOVED: "removed",
}

// DockerStateKeyEnum claves de los ficheros de estado del modulo docker.
var DockerStateKeyEnum = struct {
    CONTAINERS          string
    IS_INITIALIZED      string
    SINCE               string
    LAST_RUN_UNIX       string
    CPU_BY_CONTAINER_ID string
    CPU_TOTAL           string
    SYSTEM_TOTAL        string
    LAST_TS_BY_CONTAINER_ID string
}{
    CONTAINERS:              "containers",
    IS_INITIALIZED:          "is_initialized",
    SINCE:                   "since",
    LAST_RUN_UNIX:           "last_run_unix",
    CPU_BY_CONTAINER_ID:     "cpu_by_container_id",
    CPU_TOTAL:               "cpu_total",
    SYSTEM_TOTAL:            "system_total",
    LAST_TS_BY_CONTAINER_ID: "last_ts_by_container_id",
}

// DockerStateFileEnum ficheros de estado (dentro de APP_STATE_PATH), uno por caso de uso.
var DockerStateFileEnum = struct {
    CONTAINERS string
    EVENTS     string
    STATS      string
    LOGS       string
}{
    CONTAINERS: "docker-containers.json",
    EVENTS:     "docker-events.json",
    STATS:      "docker-stats.json",
    LOGS:       "docker-logs.json",
}

// DockerMessageEnum mensajes de error ({0}... los rellena sharedservices.Tr).
var DockerMessageEnum = struct {
    DOCKER_UNAVAILABLE_X_X string

    // avisos de una pasada best-effort (siem-howto §2.8): la pasada sigue y van en warnings del resultado
    CANNOT_READ_LOGS_OF_X_X      string
    CANNOT_READ_STATS_OF_X_X     string
    EVENTS_CURSOR_X_IS_NOT_VALID string
}{
    DOCKER_UNAVAILABLE_X_X: "Docker not reachable at {0}: {1} (mount the socket into the agent)",

    CANNOT_READ_LOGS_OF_X_X:      "cannot read the logs of container {0}: {1}",
    CANNOT_READ_STATS_OF_X_X:     "cannot read the stats of container {0}: {1}",
    EVENTS_CURSOR_X_IS_NOT_VALID: "events cursor \"{0}\" is not valid: reading from now",
}

// DockerApiPathEnum rutas de la API de Docker Engine que se piden por el socket (solo GET).
var DockerApiPathEnum = struct {
    RUNNING_CONTAINERS string
    ALL_CONTAINERS     string
    CONTAINERS_PREFIX  string
    INSPECT_SUFFIX     string
    STATS_SUFFIX       string
    LOGS_SUFFIX        string
    VERSION            string
    EVENTS             string
}{
    RUNNING_CONTAINERS: "/containers/json",
    ALL_CONTAINERS:     "/containers/json?all=1",
    CONTAINERS_PREFIX:  "/containers/",
    INSPECT_SUFFIX:     "/json",
    STATS_SUFFIX:       "/stats?stream=false&one-shot=true",
    LOGS_SUFFIX:        "/logs?",
    VERSION:            "/version",
    EVENTS:             "/events?",
}

// DockerInspectKeyEnum claves del JSON de la API de Docker: el resumen de GET /containers/json, el inspect de
// GET /containers/{id}/json y GET /version. Las usan este modulo e infraversions.
var DockerInspectKeyEnum = struct {
    ID               string
    NAME             string
    // los nombres de un contenedor en la lista (GET /containers/json: ["/cont-nginx"]); el inspect trae NAME
    NAMES            string
    STATE            string
    STATUS           string
    RUNNING          string
    HEALTH           string
    OOM_KILLED       string
    EXIT_CODE        string
    FINISHED_AT      string
    RESTART_COUNT    string
    CONFIG           string
    IMAGE            string
    ENV              string
    LABELS           string
    TTY              string
    HOST_CONFIG      string
    NETWORK_MODE     string
    NETWORK_SETTINGS string
    PORTS            string
    HOST_IP          string
    HOST_PORT        string
    VERSION          string
}{
    ID:               "Id",
    NAME:             "Name",
    NAMES:            "Names",
    STATE:            "State",
    STATUS:           "Status",
    RUNNING:          "Running",
    HEALTH:           "Health",
    OOM_KILLED:       "OOMKilled",
    EXIT_CODE:        "ExitCode",
    FINISHED_AT:      "FinishedAt",
    RESTART_COUNT:    "RestartCount",
    CONFIG:           "Config",
    IMAGE:            "Image",
    ENV:              "Env",
    LABELS:           "Labels",
    TTY:              "Tty",
    HOST_CONFIG:      "HostConfig",
    NETWORK_MODE:     "NetworkMode",
    NETWORK_SETTINGS: "NetworkSettings",
    PORTS:            "Ports",
    HOST_IP:          "HostIp",
    HOST_PORT:        "HostPort",
    VERSION:          "Version",
}

// INSPECT_NAME_PREFIX el Name del inspect llega con una barra delante ("/cont-nginx").
const INSPECT_NAME_PREFIX = "/"

// DockerApiQueryEnum parametros de la query de logs y eventos de la API de Docker. since y until van como
// UNIX_WITH_NANOS ("1794768571.042000000"): con segundos enteros, un evento en la fraccion entre dos ventanas no
// entraba en ninguna.
var DockerApiQueryEnum = struct {
    SINCE           string
    UNTIL           string
    STDOUT          string
    STDERR          string
    TIMESTAMPS      string
    TAIL            string
    IS_ENABLED      string
    UNIX_WITH_NANOS string
}{
    SINCE:           "since",
    UNTIL:           "until",
    STDOUT:          "stdout",
    STDERR:          "stderr",
    TIMESTAMPS:      "timestamps",
    TAIL:            "tail",
    IS_ENABLED:      "1",
    UNIX_WITH_NANOS: "%d.%09d",
}

// DockerLimitEnum topes y factores del modulo.
//   - MESSAGE_MAX_LENGTH: el backend guarda hasta 8000 caracteres por mensaje.
//   - MAX_DAEMON_EVENTS_PER_ROUND: una rafaga (docker compose down de 50 contenedores) no debe generar un lote gigante.
//   - SHORT_ID_LENGTH: el id corto de un contenedor, como docker ps (y el hostname dentro de un contenedor).
//   - EVENTS_SCANNER_*: buffer de lectura de GET /events (inicial y maximo por linea).
//   - UNKNOWN_CPU_PERCENT: sin muestra anterior no se sabe el % de cpu.
var DockerLimitEnum = struct {
    MESSAGE_MAX_LENGTH            int
    MAX_DAEMON_EVENTS_PER_ROUND   int
    SHORT_ID_LENGTH               int
    EVENTS_SCANNER_INITIAL_BYTES  int
    EVENTS_SCANNER_MAX_LINE_BYTES int
    PERCENT                       float64
    ROUNDING_FACTOR               float64
    UNKNOWN_CPU_PERCENT           float64
    DEFAULT_ONLINE_CPUS           float64
    BYTES_PER_KIBIBYTE            float64
}{
    MESSAGE_MAX_LENGTH:            8000,
    MAX_DAEMON_EVENTS_PER_ROUND:   1000,
    SHORT_ID_LENGTH:               12,
    EVENTS_SCANNER_INITIAL_BYTES:  64 * 1024,
    EVENTS_SCANNER_MAX_LINE_BYTES: 1 << 20,
    PERCENT:                       100,
    ROUNDING_FACTOR:               100,
    UNKNOWN_CPU_PERCENT:           -1,
    DEFAULT_ONLINE_CPUS:           1,
    BYTES_PER_KIBIBYTE:            1024,
}

// DockerDaemonEventKeyEnum claves de un evento de GET /events.
var DockerDaemonEventKeyEnum = struct {
    TYPE       string
    ACTION     string
    ACTOR      string
    ATTRIBUTES string
    ID         string
    NAME       string
    IMAGE      string
    EXIT_CODE  string
    SIGNAL     string
    TIME       string
}{
    TYPE:       "Type",
    ACTION:     "Action",
    ACTOR:      "Actor",
    ATTRIBUTES: "Attributes",
    ID:         "ID",
    NAME:       "name",
    IMAGE:      "image",
    EXIT_CODE:  "exitCode",
    SIGNAL:     "signal",
    TIME:       "time",
}

// DockerDaemonEventEnum valores de los eventos del daemon.
//   - IGNORED_ACTION_PREFIX: un healthcheck o un docker exec generan exec_create / exec_start / exec_die en cada
//     ejecucion: ruido.
//   - CONTAINER_TYPE: el Type de los eventos de un contenedor (su source_name es el contenedor).
//   - DAEMON_SOURCE_NAME: source_name de los que no son de un contenedor (imagenes, redes, volumenes, el daemon).
var DockerDaemonEventEnum = struct {
    IGNORED_ACTION_PREFIX string
    CONTAINER_TYPE        string
    DAEMON_SOURCE_NAME    string
}{
    IGNORED_ACTION_PREFIX: "exec_",
    CONTAINER_TYPE:        "container",
    DAEMON_SOURCE_NAME:    "docker-daemon",
}

// DockerStatsKeyEnum claves de GET /containers/{id}/stats?stream=false&one-shot=true.
var DockerStatsKeyEnum = struct {
    CPU_STATS           string
    CPU_USAGE           string
    TOTAL_USAGE         string
    PERCPU_USAGE        string
    SYSTEM_CPU_USAGE    string
    ONLINE_CPUS         string
    MEMORY_STATS        string
    USAGE               string
    LIMIT               string
    STATS               string
    INACTIVE_FILE       string
    TOTAL_INACTIVE_FILE string
    NETWORKS            string
    RX_BYTES            string
    TX_BYTES            string
}{
    CPU_STATS:           "cpu_stats",
    CPU_USAGE:           "cpu_usage",
    TOTAL_USAGE:         "total_usage",
    PERCPU_USAGE:        "percpu_usage",
    SYSTEM_CPU_USAGE:    "system_cpu_usage",
    ONLINE_CPUS:         "online_cpus",
    MEMORY_STATS:        "memory_stats",
    USAGE:               "usage",
    LIMIT:               "limit",
    STATS:               "stats",
    INACTIVE_FILE:       "inactive_file",
    TOTAL_INACTIVE_FILE: "total_inactive_file",
    NETWORKS:            "networks",
    RX_BYTES:            "rx_bytes",
    TX_BYTES:            "tx_bytes",
}

// DockerLogStreamEnum la respuesta de GET /containers/{id}/logs?timestamps=1. Sin TTY va multiplexada en tramas:
// cabecera de 8 bytes [stream, 0, 0, 0, tamano uint32 big-endian] + datos (stream 1 = stdout, 2 = stderr). Cada linea
// empieza por la marca de tiempo RFC3339Nano y TIMESTAMP_SEPARATOR.
var DockerLogStreamEnum = struct {
    STDOUT              string
    STDERR              string
    FRAME_HEADER_LENGTH int
    FRAME_SIZE_OFFSET   int
    FRAME_STDOUT        byte
    FRAME_STDERR        byte
    TIMESTAMP_SEPARATOR string
    WINDOWS_LINE_BREAK  string
    LINE_BREAK          string
    TRAILING_BLANKS     string
}{
    STDOUT:              "stdout",
    STDERR:              "stderr",
    FRAME_HEADER_LENGTH: 8,
    FRAME_SIZE_OFFSET:   4,
    FRAME_STDOUT:        1,
    FRAME_STDERR:        2,
    TIMESTAMP_SEPARATOR: " ",
    WINDOWS_LINE_BREAK:  "\r\n",
    LINE_BREAK:          "\n",
    TRAILING_BLANKS:     " \t",
}

// DockerFormatEnum los mensajes legibles de los eventos de Docker (fmt):
//
//   cont-web: running -> exited (exit 137, OOM killed) · image nginx
//   cpu 12.3% · mem 256.0 MiB / 7.7 GiB (3.3%) · net rx 1.2 MiB tx 300.0 KiB
//   container die cont-web (exitCode=137) · image nginx
var DockerFormatEnum = struct {
    STATUS_CHANGED     string
    RESTARTED          string
    HEALTH_CHANGED     string
    REMOVED            string
    APPEARED           string
    CURRENT_STATE      string
    IMAGE_SUFFIX       string
    STATE_WITH_DETAILS string
    EXIT_CODE          string
    OOM_KILLED         string
    DETAILS_SEPARATOR  string
    NONE               string
    CPU_NOT_AVAILABLE  string
    CPU_PERCENT        string
    STATS              string
    DAEMON_EVENT       string
    DAEMON_DETAILS     string
    DAEMON_EXIT_CODE   string
    DAEMON_SIGNAL      string
    BYTES              string
    BYTES_WITH_UNIT    string
    BYTE_UNITS         []string
}{
    STATUS_CHANGED:     "%s: %s -> %s%s",
    RESTARTED:          "%s: restarted (restart count %d), now %s%s",
    HEALTH_CHANGED:     "%s: health %s -> %s%s",
    REMOVED:            "%s: removed (was %s)%s",
    APPEARED:           "%s: new container, %s%s",
    CURRENT_STATE:      "%s: %s%s",
    IMAGE_SUFFIX:       " · image ",
    STATE_WITH_DETAILS: "%s (%s)",
    EXIT_CODE:          "exit %d",
    OOM_KILLED:         "OOM killed",
    DETAILS_SEPARATOR:  ", ",
    NONE:               "none",
    CPU_NOT_AVAILABLE:  "cpu n/a",
    CPU_PERCENT:        "cpu %.1f%%",
    STATS:              "%s · mem %s / %s (%.1f%%) · net rx %s tx %s",
    DAEMON_EVENT:       "%s %s %s",
    DAEMON_DETAILS:     " (%s)",
    DAEMON_EXIT_CODE:   "exitCode=",
    DAEMON_SIGNAL:      "signal=",
    BYTES:              "%d B",
    BYTES_WITH_UNIT:    "%.1f %s",
    BYTE_UNITS:         []string{"B", "KiB", "MiB", "GiB", "TiB"},
}

// DockerCommandOptionEnum opciones de ./console docker-collect.
var DockerCommandOptionEnum = struct {
    // --force_stats=1: toma la muestra de recursos ya, toque o no
    FORCE_STATS string
}{
    FORCE_STATS: "force_stats",
}

// DockerCommandResultKeyEnum las partes de lo que imprime ./console docker-collect.
var DockerCommandResultKeyEnum = struct {
    STATES string
    EVENTS string
    STATS  string
    LOGS   string
}{
    STATES: "states",
    EVENTS: "events",
    STATS:  "stats",
    LOGS:   "logs",
}
