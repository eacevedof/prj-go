package enums

// AgentMessageEnum lo que el bucle del agente imprime por pasos ({0}... los rellena sharedservices.Tr). En ingles,
// como el resto.
var AgentMessageEnum = struct {
    X_NOT_AVAILABLE_ON_THIS_SYSTEM            string
    X_UNREADABLE_PROCESSES_SOCKETS            string
    X_UNREADABLE_PROCESSES_LISTENING_PROGRAMS string
    X_X_DETECTED_X_CHANGED_X_REMOVED_X_X      string

    // el arranque: app, version, endpoint, watchers, commands, metrics, connections, infra versions, docker, remote
    // config, collect y send
    STARTED_X_X_X_X_X_X_X_X_X_X_X_X string
    STOP_SIGNAL_RECEIVED            string
    X_REMOTE_CONFIG_REACHABLE_AGAIN string
    X_REMOTE_CONFIG_UPDATED_X       string
    X_X_SAMPLED_X_NOT_AVAILABLE     string
    X_X_OPENED_X_CLOSED_X_WATCHED   string
    MISSING_FOLDERS_X               string
    UNREADABLE_FILES_X              string
    X_X_LINES_FROM_X_FILES          string
    X_X_RAN_X_FAILED                string
    X_DOCKER_REACHABLE_AGAIN        string
    X_DOCKER_SUMMARY_X_X_X_X_X_X    string
    X_BACKEND_REACHABLE_AGAIN       string
    X_X_EVENTS_IN_X_BATCHES_X_X_X   string
    // un aviso o error de un paso: "<step>: <mensaje>"
    X_X string
    // la linea de consola: "[<fecha>] <texto>"
    CONSOLE_LINE_X_X string
    // separa las partes de un mismo aviso (avisos de la config remota, problemas de las carpetas vigiladas)
    PARTS_SEPARATOR string
    // separa los elementos de una lista dentro de un aviso (carpetas, ficheros)
    LIST_SEPARATOR string
    ON             string
    OFF            string
}{
    X_NOT_AVAILABLE_ON_THIS_SYSTEM:            "{0}: not available on this system (warned to the backend once)",
    X_UNREADABLE_PROCESSES_SOCKETS:            "{0} processes could not be read: their sockets show process ? (run as root)",
    X_UNREADABLE_PROCESSES_LISTENING_PROGRAMS: "{0} processes could not be read: their listening programs are left out (run as root)",
    X_X_DETECTED_X_CHANGED_X_REMOVED_X_X:      "{0}: {1} detected, {2} changed, {3} removed · {4} components ({5} exposed)",

    STARTED_X_X_X_X_X_X_X_X_X_X_X_X: "{0} v{1} -> {2} · {3} watchers, {4} commands, {5} metrics, connections {6}, infra versions {7}, docker {8}, remote config {9} · collect every {10} s, send every {11} s",
    STOP_SIGNAL_RECEIVED:            "stop signal received: bye (pending events stay in the spool)",
    X_REMOTE_CONFIG_REACHABLE_AGAIN: "{0}: remote config reachable again",
    X_REMOTE_CONFIG_UPDATED_X:       "{0}: remote config updated, {1} monitors",
    X_X_SAMPLED_X_NOT_AVAILABLE:     "{0}: {1} sampled, {2} not available",
    X_X_OPENED_X_CLOSED_X_WATCHED:   "{0}: {1} opened, {2} closed · {3} watched",
    MISSING_FOLDERS_X:               "missing folders: {0}",
    UNREADABLE_FILES_X:              "unreadable files: {0}",
    X_X_LINES_FROM_X_FILES:          "{0}: {1} lines from {2} files",
    X_X_RAN_X_FAILED:                "{0}: {1} ran, {2} with exit code != 0",
    X_DOCKER_REACHABLE_AGAIN:        "{0}: docker reachable again",
    X_DOCKER_SUMMARY_X_X_X_X_X_X:    "{0}: {1} containers ({2} running) · {3} changes · {4} daemon events · {5} stats · {6} log lines",
    X_BACKEND_REACHABLE_AGAIN:       "{0}: backend reachable again",
    X_X_EVENTS_IN_X_BATCHES_X_X_X:   "{0}: {1} events in {2} batches sent · {3} rejected · {4} dropped · {5} pending",
    X_X:                             "{0}: {1}",
    CONSOLE_LINE_X_X:                "[{0}] {1}",
    PARTS_SEPARATOR:                 " · ",
    LIST_SEPARATOR:                  ", ",
    ON:                              "on",
    OFF:                             "off",
}
