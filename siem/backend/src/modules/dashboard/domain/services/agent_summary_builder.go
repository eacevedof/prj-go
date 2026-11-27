package services

import (
    "slices"
    "strings"

    sharedservices "siem-backend/src/modules/shared/domain/services"

    agentsenums "siem-backend/src/modules/agents/domain/enums"
    agentsentities "siem-backend/src/modules/agents/domain/entities"
    agentsservices "siem-backend/src/modules/agents/domain/services"

    eventsenums "siem-backend/src/modules/events/domain/enums"

    "siem-backend/src/modules/dashboard/domain/enums"
)

// AgentSummaryBuilder la fila de un agente que pinta el panel: sus datos, su estado (online/offline/... calculado con
// la hora del servidor) y sus contadores de 24 h. La usan el detalle de un proyecto (que le suma sus sources) y el
// listado global de agentes (que le suma su proyecto).
type AgentSummaryBuilder struct {
    agentStatusResolver *agentsservices.AgentStatusResolver
    eventsStatsCounter  *EventsStatsCounter
}

func AgentSummaryBuilderGetInstance() *AgentSummaryBuilder {
    return &AgentSummaryBuilder{
        agentStatusResolver: agentsservices.AgentStatusResolverGetInstance(),
        eventsStatsCounter:  EventsStatsCounterGetInstance(),
    }
}

// GetEventsCountBySeverity las filas de GetEventsStatsByAgentIdSince o ByProjectIdSince (severity, n_events) a severity => n.
func (b *AgentSummaryBuilder) GetEventsCountBySeverity(eventsStats []map[string]any) map[string]int {
    eventsCountBySeverity := map[string]int{}
    for _, severityStats := range eventsStats {
        eventsCountBySeverity[sharedservices.ToString(severityStats[eventsenums.EventsKeyEnum.SEVERITY])] = sharedservices.ToInt(severityStats[enums.DashboardKeyEnum.N_EVENTS])
    }
    return eventsCountBySeverity
}

// GetAgentSummary sin sources ni proyecto: cada caso de uso añade lo suyo.
func (b *AgentSummaryBuilder) GetAgentSummary(agentEntity *agentsentities.AgentEntity, eventsCountBySeverity map[string]int, nowDt string) map[string]any {
    return map[string]any{
        enums.DashboardKeyEnum.AGENT_ID:      agentEntity.GetId(),
        agentsenums.AgentsKeyEnum.AGENT_UUID: agentEntity.GetAgentUuid(),
        agentsenums.AgentsKeyEnum.AGENT_NAME: agentEntity.GetAgentName(),
        agentsenums.AgentsKeyEnum.AGENT_STATUS: b.agentStatusResolver.GetAgentStatus(
            agentEntity.IsEnabled(), agentEntity.GetLastSeenAt(), agentEntity.GetHeartbeatIntervalSeconds(), nowDt,
        ),
        agentsenums.AgentsKeyEnum.HEARTBEAT_INTERVAL_SECONDS: agentEntity.GetHeartbeatIntervalSeconds(),
        agentsenums.AgentsKeyEnum.IS_ENABLED:                 agentEntity.IsEnabled(),
        agentsenums.AgentsKeyEnum.HOST_NAME:                  agentEntity.GetHostName(),
        agentsenums.AgentsKeyEnum.HOST_OS:                    agentEntity.GetHostOs(),
        agentsenums.AgentsKeyEnum.HOST_IP:                    agentEntity.GetHostIp(),
        agentsenums.AgentsKeyEnum.CLIENT_VERSION:             agentEntity.GetClientVersion(),
        agentsenums.AgentsKeyEnum.CLIENT_PATH:                agentEntity.GetClientPath(),
        agentsenums.AgentsKeyEnum.LAST_SEEN_AT:               agentEntity.GetLastSeenAt(),
        enums.DashboardKeyEnum.EVENTS_24H:                    b.eventsStatsCounter.GetTotal(eventsCountBySeverity),
        enums.DashboardKeyEnum.WARNINGS_24H:                  eventsCountBySeverity[eventsenums.EventSeverityEnum.WARNING],
        enums.DashboardKeyEnum.ERRORS_24H:                    eventsCountBySeverity[eventsenums.EventSeverityEnum.ERROR],
        enums.DashboardKeyEnum.CRITICALS_24H:                 eventsCountBySeverity[eventsenums.EventSeverityEnum.CRITICAL],
    }
}

// GetAgentEntitiesByProjectId los agentes repartidos por proyecto, cada lista A→Z por nombre sin distinguir mayusculas.
func (b *AgentSummaryBuilder) GetAgentEntitiesByProjectId(agentEntities []*agentsentities.AgentEntity) map[int][]*agentsentities.AgentEntity {
    agentEntitiesByProjectId := map[int][]*agentsentities.AgentEntity{}
    for _, agentEntity := range agentEntities {
        agentEntitiesByProjectId[agentEntity.GetProjectId()] = append(agentEntitiesByProjectId[agentEntity.GetProjectId()], agentEntity)
    }
    for _, projectAgentEntities := range agentEntitiesByProjectId {
        slices.SortStableFunc(projectAgentEntities, func(left *agentsentities.AgentEntity, right *agentsentities.AgentEntity) int {
            return strings.Compare(strings.ToLower(left.GetAgentName()), strings.ToLower(right.GetAgentName()))
        })
    }
    return agentEntitiesByProjectId
}
