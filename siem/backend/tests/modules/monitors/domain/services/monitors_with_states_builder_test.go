package services

import (
    "testing"

    "siem-backend/tests"

    "siem-backend/src/modules/monitors/domain/entities"
    "siem-backend/src/modules/monitors/domain/services"
)

func getMonitorEntity(t *testing.T, monitorUuid string, monitorName string) *entities.MonitorEntity {
    monitorEntity, err := entities.MonitorEntityFromPrimitives(map[string]any{
        "id": 1, "monitor_uuid": monitorUuid, "project_id": 1, "project_uuid": "prj-1", "monitor_type": "cpu",
        "monitor_name": monitorName, "is_enabled": 1, "interval_seconds": 60,
    })
    tests.AssertNil(t, err)
    return monitorEntity
}

func TestStatesAreJoinedByNameIgnoringCase(t *testing.T) {
    monitors := services.MonitorsWithStatesBuilderGetInstance().GetMonitorsWithStates(
        []*entities.MonitorEntity{getMonitorEntity(t, "mon-1", "CPU-web"), getMonitorEntity(t, "mon-2", "disco")},
        []map[string]any{
            {"source_name": "cpu-web", "agent_uuid": "agent-1", "agent_name": "web-01", "last_event_at": "2026-11-27 10:00:00", "last_severity": "info", "last_message": "cpu 12%"},
        },
    )
    tests.AssertEquals(t, 2, len(monitors))
    tests.AssertEquals(t, 1, len(monitors[0].States))
    tests.AssertEquals(t, "web-01", monitors[0].States[0].AgentName)
    tests.AssertEquals(t, 0, len(monitors[1].States))
}

func TestWithProjectIsSortedByMonitorName(t *testing.T) {
    monitorsWithStatesBuilder := services.MonitorsWithStatesBuilderGetInstance()
    monitors := monitorsWithStatesBuilder.GetWithProjectSortedByName(
        monitorsWithStatesBuilder.GetMonitorsWithStates([]*entities.MonitorEntity{
            getMonitorEntity(t, "mon-1", "red"), getMonitorEntity(t, "mon-2", "CPU"), getMonitorEntity(t, "mon-3", "disco"),
        }, nil),
        "infra-test",
    )
    names := []string{}
    for _, monitor := range monitors {
        names = append(names, monitor.MonitorName+"@"+monitor.ProjectName)
    }
    tests.AssertEquals(t, []string{"CPU@infra-test", "disco@infra-test", "red@infra-test"}, names)
}
