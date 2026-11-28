const CRITICAL = "critical";
const HIGH = "high";
const MEDIUM = "medium";
const LOW = "low";
const UNKNOWN = "unknown";

/**
 * Gravedad de una CVE (la normaliza el backend). VALUES de mas a menos grave; RANKS para ordenar; BADGES = la clase
 * de pastilla del panel que le toca (las de los eventos: critical, error, warning, info, debug).
 */
export const CveSeverityEnum = Object.freeze({
    CRITICAL,
    HIGH,
    MEDIUM,
    LOW,
    UNKNOWN,
    VALUES: Object.freeze([CRITICAL, HIGH, MEDIUM, LOW, UNKNOWN]),
    RANKS: Object.freeze({ [CRITICAL]: 4, [HIGH]: 3, [MEDIUM]: 2, [LOW]: 1, [UNKNOWN]: 0 }),
    // sin gravedad minima en el filtro: por debajo de todos los RANKS
    NO_MINIMUM_RANK: -1,
    LABELS: Object.freeze({ [CRITICAL]: "crítica", [HIGH]: "alta", [MEDIUM]: "media", [LOW]: "baja", [UNKNOWN]: "sin puntuar" }),
    BADGES: Object.freeze({ [CRITICAL]: "critical", [HIGH]: "error", [MEDIUM]: "warning", [LOW]: "info", [UNKNOWN]: "debug" }),
});
