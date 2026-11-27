package getcve

import (
    "strings"

    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/application"

    "siem-backend/src/modules/cves/domain/enums"
)

// GetCveDto GET /api/v1/cves/:cve_id: un CVE-... o un id de OSV (GHSA-..., BIT-...). Un CVE se pasa a mayusculas
// (/cves/cve-2024-1 es CVE-2024-1); el id de OSV se queda tal cual (GHSA-whxg-wx83-85p5 lleva minusculas).
type GetCveDto struct {
    application.AbstractInputDto
    cveId string
}

func GetCveDtoFromPrimitives(primitives map[string]any) *GetCveDto {
    cveId := sharedservices.GetTrimmedString(primitives, "cveId")
    if upperCveId := strings.ToUpper(cveId); strings.HasPrefix(upperCveId, enums.CveIdEnum.PREFIX) {
        cveId = upperCveId
    }
    return &GetCveDto{
        AbstractInputDto: application.NewAbstractInputDto(primitives),
        cveId:            cveId,
    }
}

func (d *GetCveDto) GetCveId() string {
    return d.cveId
}
