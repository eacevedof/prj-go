package createagent

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"

    "siem-backend/src/modules/agents/domain/entities"
)

type CreateAgentResultDto struct {
    // el agente creado (AgentEntity.ToPrimitives) + su api_token en claro, solo aqui, y la url de ingesta de su .env
    agent       entities.AgentPrimitives
    apiToken    string
    endpointUrl string
}

func CreateAgentResultDtoFromPrimitives(primitives map[string]any) *CreateAgentResultDto {
    agent, _ := primitives["agent"].(entities.AgentPrimitives)
    return &CreateAgentResultDto{
        agent:       agent,
        apiToken:    sharedservices.GetTrimmedString(primitives, "apiToken"),
        endpointUrl: sharedservices.GetTrimmedString(primitives, "endpointUrl"),
    }
}

func (d *CreateAgentResultDto) GetAgent() entities.AgentPrimitives {
    return d.agent
}

func (d *CreateAgentResultDto) GetApiToken() string {
    return d.apiToken
}

func (d *CreateAgentResultDto) GetEndpointUrl() string {
    return d.endpointUrl
}

func (d *CreateAgentResultDto) ToArray() entities.AgentWithApiTokenPrimitives {
    return entities.AgentWithApiTokenPrimitives{AgentPrimitives: d.agent, ApiToken: d.apiToken, EndpointUrl: d.endpointUrl}
}
