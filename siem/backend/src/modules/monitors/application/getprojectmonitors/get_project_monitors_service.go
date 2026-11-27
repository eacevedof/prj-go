package getprojectmonitors

import (
    "siem-backend/src/core/config"

    projectsrepositories "siem-backend/src/modules/projects/infrastructure/repositories"

    "siem-backend/src/modules/monitors/domain/enums"
    "siem-backend/src/modules/monitors/domain/services"
    "siem-backend/src/modules/monitors/infrastructure/repositories"
    "siem-backend/src/modules/monitors/domain/exceptions"
)

// GetProjectMonitorsService los monitores de un proyecto (activos o no) para la tabla del panel, cada uno con su
// ultimo valor en cada agente que ya haya mandado algo.
type GetProjectMonitorsService struct {
    projectsReaderSqliteRepository *projectsrepositories.ProjectsReaderSqliteRepository
    monitorsReaderSqliteRepository *repositories.MonitorsReaderSqliteRepository
    monitorsWithStatesBuilder      *services.MonitorsWithStatesBuilder
}

func GetProjectMonitorsServiceGetInstance() *GetProjectMonitorsService {
    return &GetProjectMonitorsService{
        projectsReaderSqliteRepository: projectsrepositories.ProjectsReaderSqliteRepositoryGetInstance(),
        monitorsReaderSqliteRepository: repositories.MonitorsReaderSqliteRepositoryGetInstance(),
        monitorsWithStatesBuilder:      services.MonitorsWithStatesBuilderGetInstance(),
    }
}

// Invoke error: *MonitorsException (404) o uno inesperado.
func (s *GetProjectMonitorsService) Invoke(getProjectMonitorsDto *GetProjectMonitorsDto) (*GetProjectMonitorsResultDto, error) {
    projectEntity, err := s.projectsReaderSqliteRepository.GetProjectByProjectUuid(getProjectMonitorsDto.GetProjectUuid())
    if err != nil {
        return nil, err
    }
    if projectEntity == nil {
        return nil, exceptions.NotFoundCustom(config.Tr(enums.MonitorsMessageEnum.PROJECT_X_NOT_FOUND, getProjectMonitorsDto.GetProjectUuid()))
    }

    monitorEntities, err := s.monitorsReaderSqliteRepository.GetMonitorsByProjectId(projectEntity.GetId())
    if err != nil {
        return nil, err
    }
    stateRows, err := s.monitorsReaderSqliteRepository.GetMonitorStatesByProjectId(projectEntity.GetId())
    if err != nil {
        return nil, err
    }
    return GetProjectMonitorsResultDtoFromPrimitives(map[string]any{
        "monitors": s.monitorsWithStatesBuilder.GetMonitorsWithStates(monitorEntities, stateRows),
    }), nil
}
