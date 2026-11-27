package getallagents

import (
    "siem-backend/src/modules/shared/infrastructure/components/datetimer"

    projectsrepositories "siem-backend/src/modules/projects/infrastructure/repositories"

    agentsentities "siem-backend/src/modules/agents/domain/entities"
    agentsrepositories "siem-backend/src/modules/agents/infrastructure/repositories"

    "siem-backend/src/modules/dashboard/domain/enums"
    "siem-backend/src/modules/dashboard/domain/services"
    "siem-backend/src/modules/dashboard/infrastructure/repositories"
    "siem-backend/src/modules/dashboard/domain/exceptions"
)

// GetAllAgentsService todos los agentes de todos los proyectos para la pantalla "Agentes" del panel: los mismos datos
// que en el detalle de un proyecto (estado, host, cliente, contadores de 24 h; sin sources) mas su proyecto.
// Orden: proyecto A-Z y, dentro, agente A-Z.
type GetAllAgentsService struct {
    dateTimer                       *datetimer.DateTimer
    projectsReaderSqliteRepository  *projectsrepositories.ProjectsReaderSqliteRepository
    agentsReaderSqliteRepository    *agentsrepositories.AgentsReaderSqliteRepository
    dashboardReaderSqliteRepository *repositories.DashboardReaderSqliteRepository
    agentSummaryBuilder             *services.AgentSummaryBuilder

    nowDt string
}

func GetAllAgentsServiceGetInstance() *GetAllAgentsService {
    return &GetAllAgentsService{
        dateTimer:                       datetimer.GetInstance(),
        projectsReaderSqliteRepository:  projectsrepositories.ProjectsReaderSqliteRepositoryGetInstance(),
        agentsReaderSqliteRepository:    agentsrepositories.AgentsReaderSqliteRepositoryGetInstance(),
        dashboardReaderSqliteRepository: repositories.DashboardReaderSqliteRepositoryGetInstance(),
        agentSummaryBuilder:             services.AgentSummaryBuilderGetInstance(),
    }
}

// Invoke error: *DashboardException (401) o uno inesperado.
func (s *GetAllAgentsService) Invoke(getAllAgentsDto *GetAllAgentsDto) (*GetAllAgentsResultDto, error) {
    if !getAllAgentsDto.IsDashboardAuthenticated() {
        return nil, exceptions.UnauthorizedInvalidToken()
    }
    s.nowDt = s.dateTimer.GetNowDtIntoTargetTz()

    // ya vienen A-Z por nombre (GetAllProjects)
    projectEntities, err := s.projectsReaderSqliteRepository.GetAllProjects()
    if err != nil {
        return nil, err
    }
    agentEntities, err := s.agentsReaderSqliteRepository.GetAllAgents()
    if err != nil {
        return nil, err
    }
    agentEntitiesByProjectId := s.agentSummaryBuilder.GetAgentEntitiesByProjectId(agentEntities)

    agents := make([]map[string]any, 0, len(agentEntities))
    for _, projectEntity := range projectEntities {
        for _, agentEntity := range agentEntitiesByProjectId[projectEntity.GetId()] {
            agent, err := s.getAgent(agentEntity)
            if err != nil {
                return nil, err
            }
            agent[enums.DashboardKeyEnum.PROJECT_UUID] = projectEntity.GetProjectUuid()
            agent[enums.DashboardKeyEnum.PROJECT_NAME] = projectEntity.GetProjectName()
            agents = append(agents, agent)
        }
    }
    return GetAllAgentsResultDtoFromPrimitives(map[string]any{"serverNow": s.nowDt, "agents": agents}), nil
}

func (s *GetAllAgentsService) getAgent(agentEntity *agentsentities.AgentEntity) (map[string]any, error) {
    eventsStats, err := s.dashboardReaderSqliteRepository.GetEventsStatsByAgentIdSince(
        agentEntity.GetId(), s.dateTimer.GetNowDtMinusSeconds(enums.DashboardConstantsEnum.LAST_24H_SECONDS),
    )
    if err != nil {
        return nil, err
    }
    return s.agentSummaryBuilder.GetAgentSummary(agentEntity, s.agentSummaryBuilder.GetEventsCountBySeverity(eventsStats), s.nowDt), nil
}
