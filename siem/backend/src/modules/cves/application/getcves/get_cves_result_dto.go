package getcves

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"

    "siem-backend/src/modules/cves/domain/entities"
)

// GetCvesPrimitives lo que devuelve la API: cuando se miro por ultima vez, cuando toca la siguiente (vacio si el worker
// esta apagado) y cada pieza del inventario con sus vulnerabilidades.
type GetCvesPrimitives struct {
    CheckedAt            string                            `json:"checked_at"`
    NextCheckAt          string                            `json:"next_check_at"`
    CheckIntervalSeconds int                               `json:"check_interval_seconds"`
    Components           []entities.CveComponentPrimitives `json:"components"`
}

type GetCvesResultDto struct {
    checkedAt            string
    nextCheckAt          string
    checkIntervalSeconds int
    components           []entities.CveComponentPrimitives
}

func GetCvesResultDtoFromPrimitives(primitives map[string]any) *GetCvesResultDto {
    components, _ := primitives["components"].([]entities.CveComponentPrimitives)
    if components == nil {
        components = []entities.CveComponentPrimitives{}
    }
    return &GetCvesResultDto{
        checkedAt:            sharedservices.GetTrimmedString(primitives, "checkedAt"),
        nextCheckAt:          sharedservices.GetTrimmedString(primitives, "nextCheckAt"),
        checkIntervalSeconds: sharedservices.GetInt(primitives, "checkIntervalSeconds"),
        components:           components,
    }
}

func (d *GetCvesResultDto) ToArray() GetCvesPrimitives {
    return GetCvesPrimitives{
        CheckedAt:            d.checkedAt,
        NextCheckAt:          d.nextCheckAt,
        CheckIntervalSeconds: d.checkIntervalSeconds,
        Components:           d.components,
    }
}
