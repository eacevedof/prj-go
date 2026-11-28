package enums

// AgentLimitEnum los tiempos fijos del bucle del agente (los de recogida y envio salen de la config).
var AgentLimitEnum = struct {
    // cada cuanto se pide al backend la config remota (los monitores del panel)
    REMOTE_CONFIG_SYNC_INTERVAL_SECONDS int
}{
    REMOTE_CONFIG_SYNC_INTERVAL_SECONDS: 60,
}
