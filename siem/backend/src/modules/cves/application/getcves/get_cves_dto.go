package getcves

import "siem-backend/src/modules/shared/application"

// GetCvesDto GET /api/v1/cves (sin parametros: el token del dashboard ya lo ha validado el controller).
type GetCvesDto struct {
    application.AbstractInputDto
}

func GetCvesDtoFromPrimitives(primitives map[string]any) *GetCvesDto {
    return &GetCvesDto{AbstractInputDto: application.NewAbstractInputDto(primitives)}
}
