const ONLINE = "online";
const OFFLINE = "offline";
const NEVER_SEEN = "never_seen";
const DISABLED = "disabled";

/**
 * Estado de un agente (lo calcula el backend: AgentStatusResolver). Lo que se ve en el filtro:
 * AgentsTextEnum.STATUS_LABELS.
 */
export const AgentStatusEnum = Object.freeze({
    ONLINE,
    OFFLINE,
    NEVER_SEEN,
    DISABLED,
    VALUES: Object.freeze([ONLINE, OFFLINE, NEVER_SEEN, DISABLED]),
});
