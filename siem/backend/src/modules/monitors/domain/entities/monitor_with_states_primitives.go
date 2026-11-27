package entities

// MonitorStatePrimitives el ultimo valor de un monitor en un agente.
type MonitorStatePrimitives struct {
    AgentUuid    string `json:"agent_uuid"`
    AgentName    string `json:"agent_name"`
    LastEventAt  string `json:"last_event_at"`
    LastSeverity string `json:"last_severity"`
    LastMessage  string `json:"last_message"`
}

// MonitorWithStatesPrimitives un monitor + su ultimo valor por agente ([] si aun no ha mandado nada).
type MonitorWithStatesPrimitives struct {
    MonitorPrimitives
    States []MonitorStatePrimitives `json:"states"`
}

// MonitorWithProjectPrimitives lo mismo + el nombre de su proyecto (listado global, GET /api/v1/monitors).
type MonitorWithProjectPrimitives struct {
    MonitorWithStatesPrimitives
    ProjectName string `json:"project_name"`
}
