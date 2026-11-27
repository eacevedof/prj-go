/**
 * Claves de un monitor tal cual las da GET /api/v1/projects/:project_uuid/monitors (snake_case).
 */
export const MonitorsKeyEnum = Object.freeze({
    MONITOR_UUID: "monitor_uuid",
    MONITOR_NAME: "monitor_name",
    MONITOR_TYPE: "monitor_type",
    AGENT_UUID: "agent_uuid",
    AGENT_NAME: "agent_name",
    IS_ENABLED: "is_enabled",
    CONFIG: "config",
    INTERVAL_SECONDS: "interval_seconds",
    WARNING_THRESHOLD: "warning_threshold",
    CRITICAL_THRESHOLD: "critical_threshold",
    // ultimo valor por agente (solo en el listado del proyecto)
    STATES: "states",
    // listado de todos los monitores (GET /api/v1/monitors): el proyecto de cada uno
    PROJECT_UUID: "project_uuid",
    PROJECT_NAME: "project_name",
    MONITORS: "monitors",

    // dentro de config (segun el tipo)
    PATH: "path",
    INTERFACE: "interface",
    PATTERN: "pattern",
    IS_RECURSIVE: "is_recursive",
    MATCH: "match",
    SEVERITY: "severity",
    IS_LOOPBACK_INCLUDED: "is_loopback_included",
    IGNORE_PROCESSES: "ignore_processes",
    IGNORE_PORTS: "ignore_ports",
    IS_DOCKER_INCLUDED: "is_docker_included",
    IS_NATIVE_INCLUDED: "is_native_included",
});
