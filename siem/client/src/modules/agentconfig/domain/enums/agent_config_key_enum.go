package enums

// AgentConfigKeyEnum claves de siem-client.json que nombran los mensajes de error del validador.
var AgentConfigKeyEnum = struct {
    COLLECT_INTERVAL_SECONDS   string
    SEND_INTERVAL_SECONDS      string
    HEARTBEAT_INTERVAL_SECONDS string
    MAX_EVENTS_PER_BATCH       string
    MAX_SPOOL_BATCHES          string
    WATCHERS                   string
    COMMANDS                   string

    // command
    INTERVAL_SECONDS string
    TIMEOUT_SECONDS  string

    // docker
    STATS_INTERVAL_SECONDS       string
    LOGS_MAX_LINES_PER_CONTAINER string
    LOGS_INCLUDE                 string
    LOGS_EXCLUDE                 string
}{
    COLLECT_INTERVAL_SECONDS:   "collect_interval_seconds",
    SEND_INTERVAL_SECONDS:      "send_interval_seconds",
    HEARTBEAT_INTERVAL_SECONDS: "heartbeat_interval_seconds",
    MAX_EVENTS_PER_BATCH:       "max_events_per_batch",
    MAX_SPOOL_BATCHES:          "max_spool_batches",
    WATCHERS:                   "watchers",
    COMMANDS:                   "commands",

    INTERVAL_SECONDS: "interval_seconds",
    TIMEOUT_SECONDS:  "timeout_seconds",

    STATS_INTERVAL_SECONDS:       "stats_interval_seconds",
    LOGS_MAX_LINES_PER_CONTAINER: "logs_max_lines_per_container",
    LOGS_INCLUDE:                 "logs_include",
    LOGS_EXCLUDE:                 "logs_exclude",
}
