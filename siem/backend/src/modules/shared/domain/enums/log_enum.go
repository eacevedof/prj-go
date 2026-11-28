package enums

// LogEnum ficheros y niveles de los logs de la app (storage/logs/YYYY-MM-DD-<tipo>.log) y lo que se apunta como ip de
// quien provoca la entrada cuando no hay cliente HTTP.
var LogEnum = struct {
    TYPE_DEBUG   string
    TYPE_INFO    string
    TYPE_SQL     string
    TYPE_WARNING string
    TYPE_ERROR   string

    LEVEL_DEBUG   string
    LEVEL_INFO    string
    LEVEL_SQL     string
    LEVEL_WARNING string
    LEVEL_ERROR   string

    CLI_CLIENT_IP_PREFIX string
    UNKNOWN_CLIENT_IP    string
}{
    TYPE_DEBUG:   "debug",
    TYPE_INFO:    "info",
    TYPE_SQL:     "sql",
    TYPE_WARNING: "warning",
    TYPE_ERROR:   "error",

    LEVEL_DEBUG:   "DEBUG",
    LEVEL_INFO:    "INFO",
    LEVEL_SQL:     "SQL",
    LEVEL_WARNING: "WARNING",
    LEVEL_ERROR:   "ERROR",

    CLI_CLIENT_IP_PREFIX: "cli-",
    UNKNOWN_CLIENT_IP:    "unknown",
}
