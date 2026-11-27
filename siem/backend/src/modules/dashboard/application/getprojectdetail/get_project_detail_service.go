package getprojectdetail

import (
    "siem-backend/src/core/config"

    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/infrastructure/components/datetimer"

    projectsentities "siem-backend/src/modules/projects/domain/entities"
    projectsrepositories "siem-backend/src/modules/projects/infrastructure/repositories"

    agentsentities "siem-backend/src/modules/agents/domain/entities"
    agentsrepositories "siem-backend/src/modules/agents/infrastructure/repositories"

    eventsenums "siem-backend/src/modules/events/domain/enums"
    eventsrepositories "siem-backend/src/modules/events/infrastructure/repositories"

    "siem-backend/src/modules/dashboard/domain/enums"
    "siem-backend/src/modules/dashboard/domain/services"
    "siem-backend/src/modules/dashboard/infrastructure/repositories"
    "siem-backend/src/modules/dashboard/domain/exceptions"
)

// GetProjectDetailService el detalle de un proyecto para el front: sus agentes (estado, host, contadores de 24 h) y,
// por agente, sus sources (cada carpeta vigilada y cada comando) con su ultimo estado.
type GetProjectDetailService struct {
    dateTimer                       *datetimer.DateTimer
    projectsReaderSqliteRepository  *projectsrepositories.ProjectsReaderSqliteRepository
    agentsReaderSqliteRepository    *agentsrepositories.AgentsReaderSqliteRepository
    sourcesReaderSqliteRepository   *eventsrepositories.SourcesReaderSqliteRepository
    dashboardReaderSqliteRepository *repositories.DashboardReaderSqliteRepository
    agentSummaryBuilder             *services.AgentSummaryBuilder

    getProjectDetailDto *GetProjectDetailDto
    projectEntity       *projectsentities.ProjectEntity
    nowDt               string
}

func GetProjectDetailServiceGetInstance() *GetProjectDetailService {
    return &GetProjectDetailService{
        dateTimer:                       datetimer.GetInstance(),
        projectsReaderSqliteRepository:  projectsrepositories.ProjectsReaderSqliteRepositoryGetInstance(),
        agentsReaderSqliteRepository:    agentsrepositories.AgentsReaderSqliteRepositoryGetInstance(),
        sourcesReaderSqliteRepository:   eventsrepositories.SourcesReaderSqliteRepositoryGetInstance(),
        dashboardReaderSqliteRepository: repositories.DashboardReaderSqliteRepositoryGetInstance(),
        agentSummaryBuilder:             services.AgentSummaryBuilderGetInstance(),
    }
}

// Invoke error: *DashboardException (401, 404) o uno inesperado.
func (s *GetProjectDetailService) Invoke(getProjectDetailDto *GetProjectDetailDto) (*GetProjectDetailResultDto, error) {
    s.getProjectDetailDto = getProjectDetailDto
    s.nowDt = s.dateTimer.GetNowDtIntoTargetTz()

    if err := s.failIfWrongInput(); err != nil {
        return nil, err
    }
    if err := s.loadProjectOrFail(); err != nil {
        return nil, err
    }

    agentEntities, err := s.agentsReaderSqliteRepository.GetAgentsByProjectId(s.projectEntity.GetId())
    if err != nil {
        return nil, err
    }
    sourcesByAgentId, err := s.getSourcesByAgentId()
    if err != nil {
        return nil, err
    }

    agents := make([]map[string]any, 0, len(agentEntities))
    for _, agentEntity := range agentEntities {
        agent, err := s.getAgent(agentEntity, sourcesByAgentId[agentEntity.GetId()])
        if err != nil {
            return nil, err
        }
        agents = append(agents, agent)
    }
    return GetProjectDetailResultDtoFromPrimitives(map[string]any{
        "project": s.projectEntity.ToPrimitives(),
        "agents":  agents,
    }), nil
}

func (s *GetProjectDetailService) failIfWrongInput() error {
    if !s.getProjectDetailDto.IsDashboardAuthenticated() {
        return exceptions.UnauthorizedInvalidToken()
    }
    return nil
}

func (s *GetProjectDetailService) loadProjectOrFail() error {
    projectUuid := s.getProjectDetailDto.GetProjectUuid()
    projectEntity, err := s.projectsReaderSqliteRepository.GetProjectByProjectUuid(projectUuid)
    if err != nil {
        return err
    }
    if projectEntity == nil {
        return exceptions.NotFoundCustom(config.Tr(enums.DashboardMessageEnum.PROJECT_X_NOT_FOUND, projectUuid))
    }
    s.projectEntity = projectEntity
    return nil
}

// getSourcesByAgentId las sources del proyecto repartidas por agente, sin la columna interna agent_id.
func (s *GetProjectDetailService) getSourcesByAgentId() (map[int][]map[string]any, error) {
    sources, err := s.sourcesReaderSqliteRepository.GetSourcesByProjectId(s.projectEntity.GetId())
    if err != nil {
        return nil, err
    }
    sourcesByAgentId := map[int][]map[string]any{}
    for _, source := range sources {
        agentId := sharedservices.ToInt(source[eventsenums.EventsKeyEnum.AGENT_ID])
        delete(source, eventsenums.EventsKeyEnum.AGENT_ID)
        sourcesByAgentId[agentId] = append(sourcesByAgentId[agentId], source)
    }
    return sourcesByAgentId, nil
}

func (s *GetProjectDetailService) getAgent(agentEntity *agentsentities.AgentEntity, sources []map[string]any) (map[string]any, error) {
    eventsStats, err := s.dashboardReaderSqliteRepository.GetEventsStatsByAgentIdSince(
        agentEntity.GetId(), s.dateTimer.GetNowDtMinusSeconds(enums.DashboardConstantsEnum.LAST_24H_SECONDS),
    )
    if err != nil {
        return nil, err
    }
    if sources == nil {
        sources = []map[string]any{}
    }
    agent := s.agentSummaryBuilder.GetAgentSummary(agentEntity, s.agentSummaryBuilder.GetEventsCountBySeverity(eventsStats), s.nowDt)
    agent[enums.DashboardKeyEnum.SOURCES] = sources
    return agent, nil
}
