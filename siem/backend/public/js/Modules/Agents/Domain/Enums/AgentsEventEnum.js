export const AgentsEventEnum = Object.freeze({
    // {projectUuid, agentName, heartbeatIntervalSeconds}
    CREATE_AGENT_REQUESTED: "agents.create-agent-requested",
    // {projectUuid, agentName, heartbeatIntervalSeconds}: el mismo alta, abierta desde Descargas (el token vuelve al asistente)
    CREATE_AGENT_FOR_INSTALL_REQUESTED: "agents.create-agent-for-install-requested",
    // {agentName, apiToken, endpointUrl}: alta hecha en el modal abierto desde Descargas; el token vuelve al asistente
    AGENT_CREATED_FOR_INSTALL: "agents.agent-created-for-install",
    // {agentUuid, agentName, heartbeatIntervalSeconds, isEnabled}
    UPDATE_AGENT_REQUESTED: "agents.update-agent-requested",
    // {agent}: "Editar" en la tabla; el agente tal cual viene del detalle del proyecto, para cargarlo en el formulario
    EDIT_AGENT_REQUESTED: "agents.edit-agent-requested",
    // {agentUuid, agentName}: ya confirmado en la fila ("Sí, borrar")
    DELETE_AGENT_REQUESTED: "agents.delete-agent-requested",
    // {projectUuid, agentUuid, agentName}: ya confirmado en la fila ("Sí, renovar"); el token anterior deja de valer
    RENEW_TOKEN_REQUESTED: "agents.renew-token-requested",
    // {agentUuid, agentName}: "Crear monitor" en la fila; lo atiende Monitors (abre su modal con ese agente fijado)
    CREATE_MONITOR_REQUESTED: "agents.create-monitor-requested",
    // {filters: {agentText, agentStatus}}: cambio un filtro de la tabla (se filtra en el front, sin pedir nada)
    AGENTS_FILTERS_CHANGED: "agents.agents-filters-changed",
    // {filters: {agentText, agentStatus}}: cambio un filtro de la pantalla Agentes (todos los proyectos)
    ALL_AGENTS_FILTERS_CHANGED: "agents.all-agents-filters-changed",
    // {agents, serverNow}: llego la lista de la pantalla Agentes (ListAllAgentsController); FilterAllAgentsController la pinta
    ALL_AGENTS_LISTED: "agents.all-agents-listed",
});
