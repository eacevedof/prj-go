export const DownloadsEventEnum = Object.freeze({
    // sin datos: "Crear agente" del asistente; abre el modal de alta de agente (el token vuelve a Descargas)
    CREATE_AGENT_REQUESTED: "downloads.create-agent-requested",
    // {agentUuid}: "Renovar token y usarlo" ya confirmado en la pestaña "Ya existe" (el token nuevo vuelve a Descargas)
    RENEW_TOKEN_REQUESTED: "downloads.renew-token-requested",
});
