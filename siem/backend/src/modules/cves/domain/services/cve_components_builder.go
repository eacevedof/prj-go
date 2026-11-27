package services

import (
    "strings"

    sharedservices "siem-backend/src/modules/shared/domain/services"

    "siem-backend/src/modules/cves/domain/enums"
    "siem-backend/src/modules/cves/domain/entities"
)

// CveComponentsBuilder junta las filas de la BD (inventario con agente y proyecto, comprobaciones por
// producto+version y vulnerabilidades por producto+version) en lo que devuelve la API.
type CveComponentsBuilder struct {
    cveSourceUrlBuilder *CveSourceUrlBuilder
}

func CveComponentsBuilderGetInstance() *CveComponentsBuilder {
    return &CveComponentsBuilder{cveSourceUrlBuilder: CveSourceUrlBuilderGetInstance()}
}

// GetComponent una fila del inventario con lo que se sabe de su producto+version (checkRow puede ser nil: aun no se
// ha mirado).
func (b *CveComponentsBuilder) GetComponent(componentRow map[string]any, checkRow map[string]any) entities.CveComponentBasePrimitives {
    component := entities.CveComponentBasePrimitives{
        ProjectUuid: sharedservices.GetTrimmedString(componentRow, enums.CvesKeyEnum.PROJECT_UUID),
        ProjectName: sharedservices.GetTrimmedString(componentRow, enums.CvesKeyEnum.PROJECT_NAME),
        AgentUuid:   sharedservices.GetTrimmedString(componentRow, enums.CvesKeyEnum.AGENT_UUID),
        AgentName:   sharedservices.GetTrimmedString(componentRow, enums.CvesKeyEnum.AGENT_NAME),
        HostName:    sharedservices.GetTrimmedString(componentRow, enums.CvesKeyEnum.HOST_NAME),
        Origin:      sharedservices.GetTrimmedString(componentRow, enums.CvesKeyEnum.ORIGIN),
        Product:     sharedservices.GetTrimmedString(componentRow, enums.CvesKeyEnum.PRODUCT),
        Version:     sharedservices.GetTrimmedString(componentRow, enums.CvesKeyEnum.VERSION),
        Name:        sharedservices.GetTrimmedString(componentRow, enums.CvesKeyEnum.NAME),
        Image:       sharedservices.GetTrimmedString(componentRow, enums.CvesKeyEnum.IMAGE),
        IsExposed:   sharedservices.ToInt(componentRow[enums.CvesKeyEnum.IS_EXPOSED]) == 1,
    }
    _, component.IsSupported = enums.CveProductSourceEnum[component.Product]
    if checkRow == nil {
        return component
    }
    component.IsSupported = sharedservices.ToInt(checkRow[enums.CvesKeyEnum.IS_SUPPORTED]) == 1
    if rawIsEol := checkRow[enums.CvesKeyEnum.IS_EOL]; rawIsEol != nil {
        isEol := sharedservices.ToInt(rawIsEol) == 1
        component.IsEol = &isEol
    }
    component.EolDate = sharedservices.GetTrimmedString(checkRow, enums.CvesKeyEnum.EOL_DATE)
    component.CheckedAt = sharedservices.GetTrimmedString(checkRow, enums.CvesKeyEnum.CHECKED_AT)
    return component
}

// GetCveSummary una fila de vulnerabilidad de un producto+version (cvss_score y epss ya como *float64: nil = NULL).
func (b *CveComponentsBuilder) GetCveSummary(matchRow map[string]any) entities.CveSummaryPrimitives {
    cveId := sharedservices.GetTrimmedString(matchRow, enums.CvesKeyEnum.CVE_ID)
    osvId := sharedservices.GetTrimmedString(matchRow, enums.CvesKeyEnum.OSV_ID)
    cvssScore, _ := matchRow[enums.CvesKeyEnum.CVSS_SCORE].(*float64)
    epss, _ := matchRow[enums.CvesKeyEnum.EPSS].(*float64)
    return entities.CveSummaryPrimitives{
        CveId:        cveId,
        OsvId:        osvId,
        Summary:      sharedservices.GetTrimmedString(matchRow, enums.CvesKeyEnum.SUMMARY),
        Severity:     sharedservices.GetTrimmedString(matchRow, enums.CvesKeyEnum.SEVERITY),
        CvssScore:    cvssScore,
        Epss:         epss,
        IsKev:        sharedservices.ToInt(matchRow[enums.CvesKeyEnum.IS_KEV]) == 1,
        FixedVersion: sharedservices.GetTrimmedString(matchRow, enums.CvesKeyEnum.FIXED_VERSION),
        SourceUrl:    b.cveSourceUrlBuilder.GetSourceUrl(cveId, osvId),
    }
}

// GetProductVersionKey la clave con la que se cruzan inventario, comprobaciones y vulnerabilidades.
func (b *CveComponentsBuilder) GetProductVersionKey(row map[string]any) string {
    return strings.Join([]string{
        sharedservices.GetTrimmedString(row, enums.CvesKeyEnum.PRODUCT), sharedservices.GetTrimmedString(row, enums.CvesKeyEnum.VERSION),
    }, enums.CvesKeySeparatorEnum.PRODUCT_VERSION)
}
