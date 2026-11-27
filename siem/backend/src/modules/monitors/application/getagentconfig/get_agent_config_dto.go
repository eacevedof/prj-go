package getagentconfig

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/application"
)

// GetAgentConfigDto GET /api/v1/agent-config: el agente autenticado por su token (authAgentId + authProjectId).
type GetAgentConfigDto struct {
    application.AbstractInputDto
    authAgentId   int
    authProjectId int
}

func GetAgentConfigDtoFromPrimitives(primitives map[string]any) *GetAgentConfigDto {
    return &GetAgentConfigDto{
        AbstractInputDto: application.NewAbstractInputDto(primitives),
        authAgentId:      sharedservices.GetInt(primitives, "authAgentId"),
        authProjectId:    sharedservices.GetInt(primitives, "authProjectId"),
    }
}

func (d *GetAgentConfigDto) GetAuthAgentId() int {
    return d.authAgentId
}

func (d *GetAgentConfigDto) GetAuthProjectId() int {
    return d.authProjectId
}
