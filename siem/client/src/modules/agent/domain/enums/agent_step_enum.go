package enums

// AgentStepEnum los pasos del bucle del agente. Cada paso que tambien se puede lanzar suelto es a la vez el alias de su
// comando de consola (console/commands.go los lee de aqui); el resto solo nombra avisos dentro de un paso.
var AgentStepEnum = struct {
    CONFIG_SYNC              string
    CONFIG_MONITORS          string
    METRICS_COLLECT          string
    CONNECTIONS_COLLECT      string
    CONNECTIONS_PROCESSES    string
    INFRA_VERSIONS_COLLECT   string
    INFRA_VERSIONS_DOCKER    string
    INFRA_VERSIONS_PROCESSES string
    INFRA_VERSIONS_WARNINGS  string
    FILES_COLLECT            string
    COMMANDS_RUN             string
    DOCKER_COLLECT           string
    EVENTS_SEND              string
}{
    CONFIG_SYNC:              "config-sync",
    CONFIG_MONITORS:          "config-monitors",
    METRICS_COLLECT:          "metrics-collect",
    CONNECTIONS_COLLECT:      "connections-collect",
    CONNECTIONS_PROCESSES:    "connections-processes",
    INFRA_VERSIONS_COLLECT:   "infra-versions-collect",
    INFRA_VERSIONS_DOCKER:    "infra-versions-docker",
    INFRA_VERSIONS_PROCESSES: "infra-versions-processes",
    INFRA_VERSIONS_WARNINGS:  "infra-versions-warnings",
    FILES_COLLECT:            "files-collect",
    COMMANDS_RUN:             "commands-run",
    DOCKER_COLLECT:           "docker-collect",
    EVENTS_SEND:              "events-send",
}
