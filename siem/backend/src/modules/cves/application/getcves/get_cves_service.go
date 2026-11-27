package getcves

import (
    "siem-backend/src/modules/shared/infrastructure/components/datetimer"
    "siem-backend/src/modules/shared/infrastructure/repositories/configuration"

    "siem-backend/src/modules/cves/domain/entities"
    "siem-backend/src/modules/cves/domain/services"
    "siem-backend/src/modules/cves/infrastructure/repositories"
)

// GetCvesService la pantalla CVE: cada pieza del inventario (agente x componente) con las vulnerabilidades de su
// producto+version, lo mas urgente primero (CveComponentsSorter). Tres consultas (inventario, comprobaciones,
// vulnerabilidades) que se juntan en memoria.
type GetCvesService struct {
    dateTimer                             *datetimer.DateTimer
    environmentReaderRawRepository        *configuration.EnvironmentReaderRawRepository
    infraComponentsReaderSqliteRepository *repositories.InfraComponentsReaderSqliteRepository
    cvesReaderSqliteRepository            *repositories.CvesReaderSqliteRepository
    cveComponentsBuilder                  *services.CveComponentsBuilder
    cveComponentsSorter                   *services.CveComponentsSorter
}

func GetCvesServiceGetInstance() *GetCvesService {
    return &GetCvesService{
        dateTimer:                             datetimer.GetInstance(),
        environmentReaderRawRepository:        configuration.GetInstance(),
        infraComponentsReaderSqliteRepository: repositories.InfraComponentsReaderSqliteRepositoryGetInstance(),
        cvesReaderSqliteRepository:            repositories.CvesReaderSqliteRepositoryGetInstance(),
        cveComponentsBuilder:                  services.CveComponentsBuilderGetInstance(),
        cveComponentsSorter:                   services.CveComponentsSorterGetInstance(),
    }
}

// Invoke error: uno inesperado (BD, o un checked_at guardado que no es "Y-m-d H:i:s").
func (s *GetCvesService) Invoke(getCvesDto *GetCvesDto) (*GetCvesResultDto, error) {
    componentRows, err := s.infraComponentsReaderSqliteRepository.GetComponentRows()
    if err != nil {
        return nil, err
    }
    checkRows, err := s.cvesReaderSqliteRepository.GetCheckRows()
    if err != nil {
        return nil, err
    }
    matchRows, err := s.cvesReaderSqliteRepository.GetMatchRows()
    if err != nil {
        return nil, err
    }
    checkedAt, err := s.cvesReaderSqliteRepository.GetLastCheckedAt()
    if err != nil {
        return nil, err
    }

    checkRowByKey := map[string]map[string]any{}
    for _, checkRow := range checkRows {
        checkRowByKey[s.cveComponentsBuilder.GetProductVersionKey(checkRow)] = checkRow
    }
    cvesByKey := map[string][]entities.CveSummaryPrimitives{}
    for _, matchRow := range matchRows {
        key := s.cveComponentsBuilder.GetProductVersionKey(matchRow)
        cvesByKey[key] = append(cvesByKey[key], s.cveComponentsBuilder.GetCveSummary(matchRow))
    }

    components := make([]entities.CveComponentPrimitives, 0, len(componentRows))
    for _, componentRow := range componentRows {
        key := s.cveComponentsBuilder.GetProductVersionKey(componentRow)
        // cada componente con su copia: el orden de las vulnerabilidades no se comparte entre agentes
        components = append(components, entities.CveComponentPrimitives{
            CveComponentBasePrimitives: s.cveComponentsBuilder.GetComponent(componentRow, checkRowByKey[key]),
            Cves:                       append([]entities.CveSummaryPrimitives{}, cvesByKey[key]...),
        })
    }
    s.cveComponentsSorter.SortComponents(components)

    checkIntervalSeconds := s.environmentReaderRawRepository.GetCveCheckIntervalSeconds()
    nextCheckAt, err := s.getNextCheckAt(checkedAt, checkIntervalSeconds)
    if err != nil {
        return nil, err
    }
    return GetCvesResultDtoFromPrimitives(map[string]any{
        "checkedAt":            checkedAt,
        "nextCheckAt":          nextCheckAt,
        "checkIntervalSeconds": checkIntervalSeconds,
        "components":           components,
    }), nil
}

// getNextCheckAt la ultima pasada + el intervalo; vacio si el worker esta apagado o aun no ha pasado nunca.
func (s *GetCvesService) getNextCheckAt(checkedAt string, checkIntervalSeconds int) (string, error) {
    if checkedAt == "" || checkIntervalSeconds <= 0 {
        return "", nil
    }
    return s.dateTimer.GetDtPlusSeconds(checkedAt, checkIntervalSeconds)
}
