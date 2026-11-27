package getcve

import "siem-backend/src/modules/cves/domain/entities"

type GetCveResultDto struct {
    cveDetail entities.CveDetailPrimitives
}

func GetCveResultDtoFromPrimitives(primitives map[string]any) *GetCveResultDto {
    cveDetail, _ := primitives["cveDetail"].(entities.CveDetailPrimitives)
    return &GetCveResultDto{cveDetail: cveDetail}
}

// ToArray la ficha de la vulnerabilidad con los componentes del inventario a los que afecta.
func (d *GetCveResultDto) ToArray() entities.CveDetailPrimitives {
    return d.cveDetail
}
