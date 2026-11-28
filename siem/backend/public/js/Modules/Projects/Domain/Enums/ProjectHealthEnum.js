const OK = "ok";
const WARNING = "warning";
const CRITICAL = "critical";
const EMPTY = "empty";

/**
 * Semaforo de un proyecto (lo calcula el backend: ProjectHealthResolver). Lo que se ve en el filtro:
 * ProjectsTextEnum.HEALTH_LABELS.
 */
export const ProjectHealthEnum = Object.freeze({
    OK,
    WARNING,
    CRITICAL,
    EMPTY,
    VALUES: Object.freeze([OK, WARNING, CRITICAL, EMPTY]),
});
