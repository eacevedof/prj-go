/**
 * Textos del camino feliz de la portada (los ve una persona: en español). {0} lo rellena la vista. Las tarjetas del
 * servidor van en este orden: lo que pide accion primero (fallidos, pendientes), la version al final.
 */
export const DashboardTextEnum = Object.freeze({
    QUEUE_FAILED: "1.1 Cola: lotes fallidos",
    QUEUE_FAILED_BADGE_OK: "Sin fallos",
    QUEUE_FAILED_BADGE_BAD: "Revisar",
    QUEUE_FAILED_STATUS_OK: "Cola sana",
    QUEUE_FAILED_STATUS_BAD: "Lotes sin procesar",
    QUEUE_FAILED_SUB: "los que el worker no pudo guardar",

    QUEUE_PENDING: "1.2 Cola: lotes pendientes",
    QUEUE_PENDING_BADGE_OK: "Al día",
    QUEUE_PENDING_BADGE_BUSY: "En cola",
    QUEUE_PENDING_STATUS: "{0} eventos esperando",
    QUEUE_PENDING_SUB: "los vacía el worker",

    DB_SIZE: "1.3 Tamaño de la BD",
    DB_SIZE_BADGE: "SQLite",
    DB_SIZE_STATUS: "Modo WAL",
    DB_SIZE_SUB: "eventos, agentes, monitores y cola",

    EVENTS_TOTAL: "1.4 Eventos guardados",
    EVENTS_TOTAL_BADGE_EMPTY: "Sin datos",
    EVENTS_TOTAL_BADGE: "Total",
    EVENTS_TOTAL_STATUS: "Todos los proyectos",
    EVENTS_TOTAL_SUB: "dentro de la retención",

    EVENTS_RETENTION: "1.5 Retención",
    RETENTION_DAYS: "{0} días",
    EVENTS_RETENTION_BADGE: "Limpieza",
    EVENTS_RETENTION_STATUS: "Se borra lo más antiguo",
    EVENTS_RETENTION_SUB: "eventos de más de {0} días",

    QUEUE_WORKER: "1.6 Worker",
    WORKER_OFF: "apagado",
    WORKER_EVERY: "cada {0} s",
    QUEUE_WORKER_BADGE_ON: "En marcha",
    QUEUE_WORKER_BADGE_OFF: "Apagado",
    QUEUE_WORKER_STATUS_ON: "Vacía la cola solo",
    QUEUE_WORKER_STATUS_OFF: "Hay que vaciarla a mano",
    QUEUE_WORKER_SUB_ON: "procesa los lotes de ingesta",
    QUEUE_WORKER_SUB_OFF: "./console ingest-queue-process",

    SERVER_VERSION: "1.7 Versión",
    SERVER_VERSION_STATUS: "Arrancado hace {0}",
    SERVER_VERSION_SUB: "desde {0} UTC",
});
