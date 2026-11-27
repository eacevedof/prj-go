package checkcves

import "siem-backend/src/modules/shared/application"

// CheckCvesDto la pasada de CVE no tiene parametros: la lanzan el worker de la API y ./console cve-check.
type CheckCvesDto struct {
    application.AbstractInputDto
}

func CheckCvesDtoFromPrimitives(primitives map[string]any) *CheckCvesDto {
    return &CheckCvesDto{AbstractInputDto: application.NewAbstractInputDto(primitives)}
}
