/**
 * Tipos de evento: una linea de un fichero vigilado, el resultado de un comando, de Docker (estado de un contenedor,
 * muestra de sus recursos, evento del daemon, linea de su log), una metrica del host (monitor del panel) o una conexion
 * de red que abre o cierra (monitor connections; source_name = el proceso) o una pieza de la infra del host con su
 * version (monitor infra_versions; source_name = el producto).
 */
export const EventTypeEnum = Object.freeze({
    LOG_LINE: "log_line",
    COMMAND_RESULT: "command_result",
    DOCKER_STATE: "docker_state",
    DOCKER_STATS: "docker_stats",
    DOCKER_EVENT: "docker_event",
    DOCKER_LOG: "docker_log",
    HOST_METRIC: "host_metric",
    NET_CONNECTION: "net_connection",
    INFRA_COMPONENT: "infra_component",
});
