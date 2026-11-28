package enums

// LogEnum como escribe LogTrait: un fichero por nivel (storage/logs/YYYY-MM-DD-<fichero>.log), la etiqueta del nivel
// delante de cada entrada y el origen ("cli-<ip>").
var LogEnum = struct {
    DEBUG_FILE   string
    INFO_FILE    string
    WARNING_FILE string
    ERROR_FILE   string

    DEBUG_LEVEL   string
    INFO_LEVEL    string
    WARNING_LEVEL string
    ERROR_LEVEL   string

    // el origen de cada entrada: "cli-" + la ip de la maquina (o su nombre, o UNKNOWN_ORIGIN si no hay ninguno)
    CLI_ORIGIN_PREFIX string
    UNKNOWN_ORIGIN    string
}{
    DEBUG_FILE:   "debug",
    INFO_FILE:    "info",
    WARNING_FILE: "warning",
    ERROR_FILE:   "error",

    DEBUG_LEVEL:   "DEBUG",
    INFO_LEVEL:    "INFO",
    WARNING_LEVEL: "WARNING",
    ERROR_LEVEL:   "ERROR",

    CLI_ORIGIN_PREFIX: "cli-",
    UNKNOWN_ORIGIN:    "?",
}
