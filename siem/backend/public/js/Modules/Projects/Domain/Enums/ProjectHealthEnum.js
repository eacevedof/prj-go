const OK = "ok";
const WARNING = "warning";
const CRITICAL = "critical";
const EMPTY = "empty";

/**
 * Semaforo de un proyecto (lo calcula el backend: ProjectHealthResolver). LABELS: lo que se ve en el filtro.
 */
export const ProjectHealthEnum = Object.freeze({
    OK,
    WARNING,
    CRITICAL,
    EMPTY,
    VALUES: Object.freeze([OK, WARNING, CRITICAL, EMPTY]),
    LABELS: Object.freeze({
        [OK]: "ok",
        [WARNING]: "con avisos",
        [CRITICAL]: "crítico",
        [EMPTY]: "sin datos",
    }),
});
