package services

import (
    "strings"
    "testing"

    "siem-client/tests"

    "siem-client/src/modules/agentconfig/domain/entities"
    "siem-client/src/modules/agentconfig/domain/services"
)

func TestAgentConfigUrlComesFromTheIngestUrl(t *testing.T) {
    remoteConfigParser := services.RemoteConfigParserGetInstance()
    tests.AssertEquals(t, "https://siem.example.com/api/v1/agent-config", remoteConfigParser.GetAgentConfigUrl("https://siem.example.com/api/v1/ingest-batches"))
    tests.AssertEquals(t, "http://back:8080/api/v1/agent-config", remoteConfigParser.GetAgentConfigUrl(" http://back:8080/api/v1/ingest-batches/ "))
    // una url de ingesta con otro final: se cambia su ultimo tramo
    tests.AssertEquals(t, "http://back:8080/api/v1/agent-config", remoteConfigParser.GetAgentConfigUrl("http://back:8080/api/v1/ingest"))
    tests.AssertEquals(t, "http://back:8080/agent-config", remoteConfigParser.GetAgentConfigUrl("http://back:8080"))
}

func TestRemoteConfigResponseIsValidated(t *testing.T) {
    remoteConfigParser := services.RemoteConfigParserGetInstance()
    remoteConfig, err := remoteConfigParser.GetRemoteConfigOrFail(`{"code":200,"status":true,"errors":[],"data":{"config_hash":"abc","monitors":[
        {"monitor_uuid":"monitor-1","monitor_type":"disk","monitor_name":"disco","interval_seconds":120,"config":{"path":"/data"}}
    ]}}`)
    tests.AssertNil(t, err)
    tests.AssertEquals(t, "abc", remoteConfig["config_hash"])
    remoteMonitorEntities := remoteConfigParser.GetRemoteMonitorEntities(remoteConfig)
    tests.AssertEquals(t, 1, len(remoteMonitorEntities))
    tests.AssertEquals(t, "disco", remoteMonitorEntities[0].GetMonitorName())
    tests.AssertEquals(t, 120, remoteMonitorEntities[0].GetIntervalSeconds())
    tests.AssertEquals(t, "/data", remoteMonitorEntities[0].GetConfigString("path"))
    tests.AssertEquals(t, true, remoteMonitorEntities[0].IsMetric())

    // respuestas que NO deben sustituir a la config guardada
    for _, badResponse := range []string{"<html>502</html>", `{"data":null}`, `{"data":{"monitors":"x"}}`, `{"data":{"monitors":[1]}}`} {
        _, err := remoteConfigParser.GetRemoteConfigOrFail(badResponse)
        tests.AssertNotEquals(t, nil, err)
    }
}

func getMonitorEntity(monitorUuid string, monitorType string, monitorName string, monitorConfig map[string]any) *entities.RemoteMonitorEntity {
    return entities.RemoteMonitorEntityFromPrimitives(map[string]any{
        "monitor_uuid": monitorUuid, "monitor_type": monitorType, "monitor_name": monitorName, "config": monitorConfig,
    })
}

func TestRemoteMonitorsBecomeWatchersAndMetrics(t *testing.T) {
    agentConfigEntity := entities.AgentConfigEntityFromPrimitives(entities.AgentConfigPrimitives{
        Watchers: []entities.WatcherPrimitives{{Name: "app-logs", Path: getAbsolutePath()}},
    })
    services.RemoteMonitorsMergerGetInstance().Merge(agentConfigEntity, []*entities.RemoteMonitorEntity{
        getMonitorEntity("monitor-1", "cpu", "cpu", nil),
        getMonitorEntity("monitor-2", "folder", "nginx", map[string]any{"path": getAbsolutePath(), "pattern": "*.log", "is_recursive": true}),
        getMonitorEntity("monitor-3", "log_pattern", "ssh-fallos", map[string]any{"path": getAbsolutePath(), "match": "Failed password", "severity": "ERROR"}),
        // todo lo que sigue se ignora con aviso
        getMonitorEntity("monitor-4", "folder", "app-logs", map[string]any{"path": getAbsolutePath()}),
        getMonitorEntity("monitor-5", "folder", "relativa", map[string]any{"path": "var/log"}),
        getMonitorEntity("monitor-6", "log_pattern", "regex-rota", map[string]any{"path": getAbsolutePath(), "match": "("}),
        getMonitorEntity("monitor-7", "log_pattern", "sin-match", map[string]any{"path": getAbsolutePath()}),
        getMonitorEntity("monitor-8", "teletransporte", "raro", nil),
        getMonitorEntity("", "cpu", "sin-uuid", nil),
        getMonitorEntity("monitor-9", "memory", "cpu", nil),
    })

    tests.AssertEquals(t, 1, len(agentConfigEntity.GetMetricMonitorEntities()))
    watcherEntities := agentConfigEntity.GetWatcherEntities()
    tests.AssertEquals(t, 3, len(watcherEntities))

    folderWatcherEntity := watcherEntities[1]
    tests.AssertEquals(t, "nginx", folderWatcherEntity.GetName())
    tests.AssertEquals(t, "monitor-2", folderWatcherEntity.GetMonitorUuid())
    tests.AssertEquals(t, "folder", folderWatcherEntity.GetMonitorType())
    tests.AssertEquals(t, true, folderWatcherEntity.IsRecursive())
    tests.AssertEquals(t, true, folderWatcherEntity.IsStartAtEnd())
    tests.AssertEquals(t, true, folderWatcherEntity.IsLineMatching("cualquier linea"))

    patternWatcherEntity := watcherEntities[2]
    tests.AssertEquals(t, "error", patternWatcherEntity.GetSeverity())
    tests.AssertEquals(t, "*", patternWatcherEntity.GetPattern())
    tests.AssertEquals(t, true, patternWatcherEntity.IsLineMatching("sshd: Failed password for root"))
    tests.AssertEquals(t, false, patternWatcherEntity.IsLineMatching("sshd: Accepted publickey"))

    remoteConfigWarnings := strings.Join(agentConfigEntity.GetRemoteConfigWarnings(), "\n")
    tests.AssertEquals(t, 7, len(agentConfigEntity.GetRemoteConfigWarnings()))
    for _, expectedWarning := range []string{
        "remote monitor app-logs ignored: its name is already used",
        "remote monitor relativa ignored: path must be an absolute folder path",
        "remote monitor regex-rota ignored: match is not a valid regex",
        "remote monitor sin-match ignored: match is required",
        "remote monitor raro ignored: monitor_type teletransporte",
        "remote monitor sin-uuid ignored: monitor_uuid or monitor_name",
        "remote monitor cpu ignored: its name is already used",
    } {
        tests.AssertStringContainsString(t, expectedWarning, remoteConfigWarnings)
    }
}

func TestNothingToWatchIsAllowedOnlyWithRemoteConfig(t *testing.T) {
    agentConfigValidator := services.AgentConfigValidatorGetInstance()
    emptyAgentConfigEntity := entities.AgentConfigEntityFromPrimitives(entities.AgentConfigPrimitives{})
    tests.AssertEmpty(t, agentConfigValidator.GetErrorsWithRemoteConfig(emptyAgentConfigEntity, endpointUrl, apiToken))
    tests.AssertEquals(t, []string{"watchers, commands or docker: at least one is required"}, agentConfigValidator.GetErrors(emptyAgentConfigEntity, endpointUrl, apiToken))
}

func TestLocalWatcherMatchAndSeverityAreValidated(t *testing.T) {
    agentConfigEntity := entities.AgentConfigEntityFromPrimitives(entities.AgentConfigPrimitives{
        Watchers: []entities.WatcherPrimitives{{Name: "logs", Path: getAbsolutePath(), Match: "[", Severity: "grave"}},
    })
    agentConfigErrors := strings.Join(services.AgentConfigValidatorGetInstance().GetErrors(agentConfigEntity, endpointUrl, apiToken), "\n")
    tests.AssertStringContainsString(t, "watcher logs: match is not a valid regex", agentConfigErrors)
    tests.AssertStringContainsString(t, "watcher logs: severity must be debug, info, warning, error or critical", agentConfigErrors)
}

func TestRemoteConfigWithoutHashIsComparedByContent(t *testing.T) {
    remoteConfigParser := services.RemoteConfigParserGetInstance()
    monitors := []any{map[string]any{"monitor_uuid": "monitor-1", "monitor_type": "disk"}}
    otherMonitors := []any{map[string]any{"monitor_uuid": "monitor-2", "monitor_type": "disk"}}

    // sin nada guardado: siempre cambia
    tests.AssertEquals(t, true, remoteConfigParser.IsRemoteConfigChanged(map[string]any{"config_hash": "abc", "monitors": monitors}, map[string]any{}))
    // con hash: manda el hash
    tests.AssertEquals(t, false, remoteConfigParser.IsRemoteConfigChanged(
        map[string]any{"config_hash": "abc", "monitors": monitors}, map[string]any{"config_hash": "abc", "monitors": monitors},
    ))
    tests.AssertEquals(t, true, remoteConfigParser.IsRemoteConfigChanged(
        map[string]any{"config_hash": "def", "monitors": monitors}, map[string]any{"config_hash": "abc", "monitors": monitors},
    ))
    // sin hash: el contenido (antes cambiaba en cada pasada)
    tests.AssertEquals(t, false, remoteConfigParser.IsRemoteConfigChanged(
        map[string]any{"config_hash": "", "monitors": monitors}, map[string]any{"config_hash": "", "monitors": monitors},
    ))
    tests.AssertEquals(t, true, remoteConfigParser.IsRemoteConfigChanged(
        map[string]any{"config_hash": "", "monitors": otherMonitors}, map[string]any{"config_hash": "", "monitors": monitors},
    ))
}
