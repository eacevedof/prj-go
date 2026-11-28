package services

import (
    "strings"
    "testing"

    "siem-client/tests"

    "siem-client/src/modules/agentconfig/domain/entities"
    "siem-client/src/modules/agentconfig/domain/services"
)

func TestInfraVersionsMonitorIsOnePerAgent(t *testing.T) {
    agentConfigEntity := entities.AgentConfigEntityFromPrimitives(entities.AgentConfigPrimitives{})
    tests.AssertNil(t, toAnyMonitor(agentConfigEntity.GetInfraVersionsMonitorEntityOrNil()))

    services.RemoteMonitorsMergerGetInstance().Merge(agentConfigEntity, []*entities.RemoteMonitorEntity{
        getMonitorEntity("monitor-infra", "infra_versions", "versiones", map[string]any{"is_docker_included": false}),
        getMonitorEntity("monitor-infra-2", "infra_versions", "versiones-2", nil),
    })

    infraVersionsMonitorEntity := agentConfigEntity.GetInfraVersionsMonitorEntityOrNil()
    tests.AssertEquals(t, "monitor-infra", infraVersionsMonitorEntity.GetMonitorUuid())
    tests.AssertEquals(t, true, infraVersionsMonitorEntity.IsInfraVersions())
    tests.AssertEquals(t, false, infraVersionsMonitorEntity.GetConfigBoolOrTrue("is_docker_included"))
    // sin la clave: se inventaria
    tests.AssertEquals(t, true, infraVersionsMonitorEntity.GetConfigBoolOrTrue("is_native_included"))
    tests.AssertNil(t, toAnyMonitor(agentConfigEntity.GetConnectionsMonitorEntityOrNil()))

    remoteConfigWarnings := strings.Join(agentConfigEntity.GetRemoteConfigWarnings(), "\n")
    tests.AssertStringContainsString(t, "versiones-2 ignored: this agent already has an infra_versions monitor (versiones)", remoteConfigWarnings)
}

// GetConfigBoolOrTrue: un "false" o "0" de texto es false (antes cualquier cosa que no fuera bool contaba como true).
func TestConfigBoolOrTrueReadsTextAndNumbers(t *testing.T) {
    remoteMonitorEntity := getMonitorEntity("monitor-infra", "infra_versions", "versiones", map[string]any{
        "is_bool_false": false, "is_bool_true": true, "is_text_false": "false", "is_text_zero": "0", "is_text_true": "true",
        "is_text_unknown": "nope", "is_number_zero": float64(0), "is_number_one": float64(1), "is_null": nil,
    })
    for key, expected := range map[string]bool{
        "is_bool_false": false, "is_bool_true": true, "is_text_false": false, "is_text_zero": false, "is_text_true": true,
        "is_text_unknown": false, "is_number_zero": false, "is_number_one": true, "is_null": true, "is_missing": true,
    } {
        tests.AssertEquals(t, expected, remoteMonitorEntity.GetConfigBoolOrTrue(key), key)
    }
}
