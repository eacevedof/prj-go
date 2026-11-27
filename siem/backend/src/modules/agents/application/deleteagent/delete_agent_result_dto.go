package deleteagent

import sharedservices "siem-backend/src/modules/shared/domain/services"

// DeleteAgentPrimitives lo que devuelve la API al borrar.
type DeleteAgentPrimitives struct {
    AgentUuid string `json:"agent_uuid"`
}

type DeleteAgentResultDto struct {
    agentUuid string
}

func DeleteAgentResultDtoFromPrimitives(primitives map[string]any) *DeleteAgentResultDto {
    return &DeleteAgentResultDto{agentUuid: sharedservices.GetTrimmedString(primitives, "agentUuid")}
}

func (d *DeleteAgentResultDto) ToArray() DeleteAgentPrimitives {
    return DeleteAgentPrimitives{AgentUuid: d.agentUuid}
}
