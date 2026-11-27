package getallagents

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/application"
)

// GetAllAgentsDto GET /api/v1/agents
type GetAllAgentsDto struct {
    application.AbstractInputDto
    isDashboardAuthenticated bool
}

func GetAllAgentsDtoFromPrimitives(primitives map[string]any) *GetAllAgentsDto {
    return &GetAllAgentsDto{
        AbstractInputDto:         application.NewAbstractInputDto(primitives),
        isDashboardAuthenticated: sharedservices.GetInt(primitives, "isDashboardAuthenticated") == 1,
    }
}

func (d *GetAllAgentsDto) IsDashboardAuthenticated() bool {
    return d.isDashboardAuthenticated
}
