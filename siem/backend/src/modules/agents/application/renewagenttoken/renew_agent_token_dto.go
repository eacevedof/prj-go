package renewagenttoken

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/application"
)

// RenewAgentTokenDto POST /api/v1/agents/:agent_uuid/token
type RenewAgentTokenDto struct {
    application.AbstractInputDto
    agentUuid string
}

func RenewAgentTokenDtoFromPrimitives(primitives map[string]any) *RenewAgentTokenDto {
    return &RenewAgentTokenDto{
        AbstractInputDto: application.NewAbstractInputDto(primitives),
        agentUuid:        sharedservices.GetTrimmedString(primitives, "agentUuid"),
    }
}

func (d *RenewAgentTokenDto) GetAgentUuid() string {
    return d.agentUuid
}
