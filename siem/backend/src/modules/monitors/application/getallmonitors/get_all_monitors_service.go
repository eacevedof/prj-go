package getallmonitors

import (
    projectsrepositories "siem-backend/src/modules/projects/infrastructure/repositories"

    "siem-backend/src/modules/monitors/domain/entities"
    "siem-backend/src/modules/monitors/domain/services"
    "siem-backend/src/modules/monitors/infrastructure/repositories"
)

// GetAllMonitorsService los monitores de todos los proyectos (activos o no) para la pantalla "Monitores" del panel:
// lo mismo que la tabla de un proyecto (con su ultimo valor por agente) mas el nombre del proyecto. Orden: proyecto
// A-Z y, dentro, monitor A-Z. Dos consultas por proyecto (monitores y estados): con pocos proyectos sobra.
type GetAllMonitorsService struct {
    projectsReaderSqliteRepository *projectsrepositories.ProjectsReaderSqliteRepository
    monitorsReaderSqliteRepository *repositories.MonitorsReaderSqliteRepository
    monitorsWithStatesBuilder      *services.MonitorsWithStatesBuilder
}

func GetAllMonitorsServiceGetInstance() *GetAllMonitorsService {
    return &GetAllMonitorsService{
        projectsReaderSqliteRepository: projectsrepositories.ProjectsReaderSqliteRepositoryGetInstance(),
        monitorsReaderSqliteRepository: repositories.MonitorsReaderSqliteRepositoryGetInstance(),
        monitorsWithStatesBuilder:      services.MonitorsWithStatesBuilderGetInstance(),
    }
}

// Invoke error: uno inesperado (BD).
func (s *GetAllMonitorsService) Invoke(getAllMonitorsDto *GetAllMonitorsDto) (*GetAllMonitorsResultDto, error) {
    // ya vienen A-Z por nombre
    projectEntities, err := s.projectsReaderSqliteRepository.GetAllProjects()
    if err != nil {
        return nil, err
    }

    monitors := []entities.MonitorWithProjectPrimitives{}
    for _, projectEntity := range projectEntities {
        monitorEntities, err := s.monitorsReaderSqliteRepository.GetMonitorsByProjectId(projectEntity.GetId())
        if err != nil {
            return nil, err
        }
        if len(monitorEntities) == 0 {
            continue
        }
        stateRows, err := s.monitorsReaderSqliteRepository.GetMonitorStatesByProjectId(projectEntity.GetId())
        if err != nil {
            return nil, err
        }
        monitors = append(monitors, s.monitorsWithStatesBuilder.GetWithProjectSortedByName(
            s.monitorsWithStatesBuilder.GetMonitorsWithStates(monitorEntities, stateRows), projectEntity.GetProjectName(),
        )...)
    }
    return GetAllMonitorsResultDtoFromPrimitives(map[string]any{"monitors": monitors}), nil
}
