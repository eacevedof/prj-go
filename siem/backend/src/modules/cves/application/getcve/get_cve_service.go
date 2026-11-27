package getcve

import (
    "siem-backend/src/core/config"

    sharedservices "siem-backend/src/modules/shared/domain/services"

    "siem-backend/src/modules/cves/domain/enums"
    "siem-backend/src/modules/cves/domain/entities"
    "siem-backend/src/modules/cves/domain/services"
    "siem-backend/src/modules/cves/infrastructure/repositories"
    "siem-backend/src/modules/cves/domain/exceptions"
)

// GetCveService la ficha de una vulnerabilidad (por CVE-... o por id de OSV): todo lo guardado (resumen, detalle,
// CVSS, EPSS, KEV, fechas, tramos afectados, referencias) y las piezas del inventario a las que afecta, con la version
// que la arregla en cada una.
type GetCveService struct {
    cvesReaderSqliteRepository            *repositories.CvesReaderSqliteRepository
    infraComponentsReaderSqliteRepository *repositories.InfraComponentsReaderSqliteRepository
    cveComponentsBuilder                  *services.CveComponentsBuilder
    cveSourceUrlBuilder                   *services.CveSourceUrlBuilder
}

func GetCveServiceGetInstance() *GetCveService {
    return &GetCveService{
        cvesReaderSqliteRepository:            repositories.CvesReaderSqliteRepositoryGetInstance(),
        infraComponentsReaderSqliteRepository: repositories.InfraComponentsReaderSqliteRepositoryGetInstance(),
        cveComponentsBuilder:                  services.CveComponentsBuilderGetInstance(),
        cveSourceUrlBuilder:                   services.CveSourceUrlBuilderGetInstance(),
    }
}

// Invoke error: *CvesException (400 sin id, 404 si no esta) o uno inesperado (BD).
func (s *GetCveService) Invoke(getCveDto *GetCveDto) (*GetCveResultDto, error) {
    if getCveDto.GetCveId() == "" {
        return nil, exceptions.BadRequestCustom(enums.CvesMessageEnum.CVE_ID_IS_REQUIRED)
    }
    storedVulnerability, err := s.cvesReaderSqliteRepository.GetVulnerabilityByCveIdOrOsvId(getCveDto.GetCveId())
    if err != nil {
        return nil, err
    }
    if storedVulnerability == nil {
        return nil, exceptions.NotFoundCustom(config.Tr(enums.CvesMessageEnum.CVE_X_NOT_FOUND, getCveDto.GetCveId()))
    }

    components, err := s.getAffectedComponents(storedVulnerability.Id)
    if err != nil {
        return nil, err
    }
    return GetCveResultDtoFromPrimitives(map[string]any{"cveDetail": entities.CveDetailPrimitives{
        CveId:          storedVulnerability.CveId,
        OsvId:          storedVulnerability.OsvId,
        Aliases:        storedVulnerability.Aliases,
        Summary:        storedVulnerability.Summary,
        Details:        storedVulnerability.Details,
        Severity:       storedVulnerability.Severity,
        CvssScore:      storedVulnerability.CvssScore,
        CvssVector:     storedVulnerability.CvssVector,
        Epss:           storedVulnerability.Epss,
        EpssPercentile: storedVulnerability.EpssPercentile,
        IsKev:          storedVulnerability.IsKev,
        KevDateAdded:   storedVulnerability.KevDateAdded,
        PublishedAt:    storedVulnerability.PublishedAt,
        ModifiedAt:     storedVulnerability.ModifiedAt,
        Affected:       storedVulnerability.Affected,
        References:     storedVulnerability.References,
        SourceUrl:      s.cveSourceUrlBuilder.GetSourceUrl(storedVulnerability.CveId, storedVulnerability.OsvId),
        OsvUrl:         s.cveSourceUrlBuilder.GetOsvUrl(storedVulnerability.OsvId),
        Components:     components,
    }}), nil
}

// getAffectedComponents las piezas del inventario de cada producto+version al que afecta.
func (s *GetCveService) getAffectedComponents(vulnerabilityId int) ([]entities.CveAffectedComponentPrimitives, error) {
    matchRows, err := s.cvesReaderSqliteRepository.GetMatchRowsByVulnerabilityId(vulnerabilityId)
    if err != nil {
        return nil, err
    }
    checkRows, err := s.cvesReaderSqliteRepository.GetCheckRows()
    if err != nil {
        return nil, err
    }
    checkRowByKey := map[string]map[string]any{}
    for _, checkRow := range checkRows {
        checkRowByKey[s.cveComponentsBuilder.GetProductVersionKey(checkRow)] = checkRow
    }

    components := []entities.CveAffectedComponentPrimitives{}
    for _, matchRow := range matchRows {
        componentRows, err := s.infraComponentsReaderSqliteRepository.GetComponentRowsByProductVersion(
            sharedservices.GetTrimmedString(matchRow, enums.CvesKeyEnum.PRODUCT), sharedservices.GetTrimmedString(matchRow, enums.CvesKeyEnum.VERSION),
        )
        if err != nil {
            return nil, err
        }
        checkRow := checkRowByKey[s.cveComponentsBuilder.GetProductVersionKey(matchRow)]
        for _, componentRow := range componentRows {
            components = append(components, entities.CveAffectedComponentPrimitives{
                CveComponentBasePrimitives: s.cveComponentsBuilder.GetComponent(componentRow, checkRow),
                FixedVersion:               sharedservices.GetTrimmedString(matchRow, enums.CvesKeyEnum.FIXED_VERSION),
            })
        }
    }
    return components, nil
}
