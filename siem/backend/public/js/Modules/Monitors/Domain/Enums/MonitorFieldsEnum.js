/**
 * Limites de los campos de un monitor: los mismos que MonitorFieldsValidator del backend (aqui solo para avisar
 * antes de llamar a la API).
 */
export const MonitorFieldsEnum = Object.freeze({
    MONITOR_NAME_PATTERN: /^[A-Za-z0-9._-]{1,100}$/,
    INTERVAL_MIN_SECONDS: 10,
    INTERVAL_MAX_SECONDS: 86400,
    // umbral de un tipo en porcentaje
    PERCENT_MAX: 100,
    // nombre de un proceso: sin espacios ni comas (la coma separa la lista)
    PROCESS_NAME_PATTERN: /^[^\s,]+$/,
});
