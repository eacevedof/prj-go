package getallmonitors

import "siem-backend/src/modules/shared/application"

// GetAllMonitorsDto GET /api/v1/monitors (sin parametros: el token del dashboard ya lo ha validado el controller,
// como en GET /api/v1/projects/:project_uuid/monitors)
type GetAllMonitorsDto struct {
    application.AbstractInputDto
}

func GetAllMonitorsDtoFromPrimitives(primitives map[string]any) *GetAllMonitorsDto {
    return &GetAllMonitorsDto{AbstractInputDto: application.NewAbstractInputDto(primitives)}
}
