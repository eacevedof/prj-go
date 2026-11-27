package renewagenttoken

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"

    "siem-backend/src/modules/agents/domain/entities"
)

type RenewAgentTokenResultDto struct {
    // el agente (AgentEntity.ToPrimitives) + su api_token nuevo en claro, solo aqui, y la url de ingesta de su .env
    agent       entities.AgentPrimitives
    apiToken    string
    endpointUrl string
}

func RenewAgentTokenResultDtoFromPrimitives(primitives map[string]any) *RenewAgentTokenResultDto {
    agent, _ := primitives["agent"].(entities.AgentPrimitives)
    return &RenewAgentTokenResultDto{
        agent:       agent,
        apiToken:    sharedservices.GetTrimmedString(primitives, "apiToken"),
        endpointUrl: sharedservices.GetTrimmedString(primitives, "endpointUrl"),
    }
}

func (d *RenewAgentTokenResultDto) ToArray() entities.AgentWithApiTokenPrimitives {
    return entities.AgentWithApiTokenPrimitives{AgentPrimitives: d.agent, ApiToken: d.apiToken, EndpointUrl: d.endpointUrl}
}
