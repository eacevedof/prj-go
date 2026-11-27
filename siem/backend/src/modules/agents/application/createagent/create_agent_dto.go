package createagent

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/application"

    "siem-backend/src/modules/agents/domain/entities"
)

type CreateAgentDto struct {
    application.AbstractInputDto
    projectUuid              string
    agentName                string
    heartbeatIntervalSeconds int
}

func CreateAgentDtoFromPrimitives(primitives map[string]any) *CreateAgentDto {
    heartbeatIntervalSeconds := entities.DEFAULT_HEARTBEAT_INTERVAL_SECONDS
    // "" (opcion de consola sin pasar) cuenta como ausente: se queda el valor por defecto
    if sharedservices.GetTrimmedString(primitives, "heartbeatIntervalSeconds") != "" {
        heartbeatIntervalSeconds = sharedservices.GetInt(primitives, "heartbeatIntervalSeconds")
    }
    return &CreateAgentDto{
        AbstractInputDto:         application.NewAbstractInputDto(primitives),
        projectUuid:              sharedservices.GetTrimmedString(primitives, "projectUuid"),
        agentName:                sharedservices.GetTrimmedString(primitives, "agentName"),
        heartbeatIntervalSeconds: heartbeatIntervalSeconds,
    }
}

func (d *CreateAgentDto) GetProjectUuid() string {
    return d.projectUuid
}

func (d *CreateAgentDto) GetAgentName() string {
    return d.agentName
}

func (d *CreateAgentDto) GetHeartbeatIntervalSeconds() int {
    return d.heartbeatIntervalSeconds
}
