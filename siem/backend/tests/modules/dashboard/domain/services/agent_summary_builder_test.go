package services

import (
    "testing"

    "siem-backend/tests"

    agentsentities "siem-backend/src/modules/agents/domain/entities"

    "siem-backend/src/modules/dashboard/domain/services"
)

func getAgentEntity(id int, projectId int, agentName string) *agentsentities.AgentEntity {
    return agentsentities.AgentEntityFromPrimitives(map[string]any{
        "id": id, "project_id": projectId, "agent_uuid": "agent-" + agentName, "agent_name": agentName,
        "heartbeat_interval_seconds": 60, "is_enabled": 1,
    })
}

func TestAgentSummaryHasCountersAndNoSources(t *testing.T) {
    agentSummaryBuilder := services.AgentSummaryBuilderGetInstance()
    eventsCountBySeverity := agentSummaryBuilder.GetEventsCountBySeverity([]map[string]any{
        {"severity": "info", "n_events": 10}, {"severity": "error", "n_events": 3}, {"severity": "critical", "n_events": 1},
    })
    agent := agentSummaryBuilder.GetAgentSummary(getAgentEntity(4, 1, "web-01"), eventsCountBySeverity, "2026-11-27 10:00:00")

    tests.AssertEquals(t, 14, agent["events_24h"])
    tests.AssertEquals(t, 3, agent["errors_24h"])
    tests.AssertEquals(t, 1, agent["criticals_24h"])
    tests.AssertEquals(t, 0, agent["warnings_24h"])
    tests.AssertEquals(t, "never_seen", agent["agent_status"])
    _, hasSources := agent["sources"]
    tests.AssertEquals(t, false, hasSources)
}

func TestAgentsAreGroupedByProjectAndSortedByName(t *testing.T) {
    agentEntitiesByProjectId := services.AgentSummaryBuilderGetInstance().GetAgentEntitiesByProjectId([]*agentsentities.AgentEntity{
        getAgentEntity(1, 1, "web-02"), getAgentEntity(2, 2, "db-01"), getAgentEntity(3, 1, "Api-01"), getAgentEntity(4, 1, "web-01"),
    })
    names := []string{}
    for _, agentEntity := range agentEntitiesByProjectId[1] {
        names = append(names, agentEntity.GetAgentName())
    }
    tests.AssertEquals(t, []string{"Api-01", "web-01", "web-02"}, names)
    tests.AssertEquals(t, 1, len(agentEntitiesByProjectId[2]))
}
