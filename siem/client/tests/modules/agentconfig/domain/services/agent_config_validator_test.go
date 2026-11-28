package services

import (
    "strings"
    "testing"

    "siem-client/tests"

    "siem-client/src/modules/agentconfig/domain/enums"
    "siem-client/src/modules/agentconfig/domain/entities"
    "siem-client/src/modules/agentconfig/domain/services"
)

const (
    endpointUrl = "http://localhost:9400/api/v1/ingest-batches"
    apiToken    = "token"
)

func TestValidConfigWithDefaults(t *testing.T) {
    agentConfigEntity := entities.AgentConfigEntityFromPrimitives(entities.AgentConfigPrimitives{
        Watchers: []entities.WatcherPrimitives{{Name: "app-logs", Path: getAbsolutePath()}},
        Commands: []entities.ScheduledCommandPrimitives{{Name: "disk", Command: "df -h"}},
    })
    tests.AssertEmpty(t, services.AgentConfigValidatorGetInstance().GetErrors(agentConfigEntity, endpointUrl, apiToken))
    tests.AssertEquals(t, enums.AgentConfigDefaultEnum.COLLECT_INTERVAL_SECONDS, agentConfigEntity.GetCollectIntervalSeconds())
    tests.AssertEquals(t, "*", agentConfigEntity.GetWatcherEntities()[0].GetPattern())
    tests.AssertEquals(t, "end", agentConfigEntity.GetWatcherEntities()[0].GetStartAt())
    tests.AssertEquals(t, enums.AgentConfigDefaultEnum.COMMAND_TIMEOUT_SECONDS, agentConfigEntity.GetScheduledCommandEntities()[0].GetTimeoutSeconds())
}

func TestInvalidConfigReportsEveryError(t *testing.T) {
    agentConfigEntity := entities.AgentConfigEntityFromPrimitives(entities.AgentConfigPrimitives{
        MaxEventsPerBatch: 5000,
        Watchers: []entities.WatcherPrimitives{
            {Name: "logs", Path: "relative/path", Pattern: "[", StartAt: "middle"},
            {Name: "logs", Path: getAbsolutePath()},
        },
        Commands: []entities.ScheduledCommandPrimitives{{Name: "bad name!", IntervalSeconds: 1}},
    })
    agentConfigErrors := strings.Join(services.AgentConfigValidatorGetInstance().GetErrors(agentConfigEntity, "ftp://x", ""), "\n")

    for _, expectedError := range []string{
        "APP_SIEM_ENDPOINT_URL",
        "APP_SIEM_API_TOKEN",
        "max_events_per_batch: must be between 1 and 2000",
        "path must be an absolute",
        "pattern is not a valid glob",
        "start_at must be end or beginning",
        "watchers.name: logs is duplicated",
        "commands.name: required",
        "command is required",
        "interval_seconds: must be between 5 and 86400",
    } {
        tests.AssertStringContainsString(t, expectedError, agentConfigErrors)
    }
}

func TestNothingToWatch(t *testing.T) {
    agentConfigErrors := services.AgentConfigValidatorGetInstance().GetErrors(
        entities.AgentConfigEntityFromPrimitives(entities.AgentConfigPrimitives{}), endpointUrl, apiToken,
    )
    tests.AssertEquals(t, []string{"watchers, commands or docker: at least one is required"}, agentConfigErrors)
}

func TestDockerOnlyConfigIsValidAndBadValuesAreReported(t *testing.T) {
    agentConfigValidator := services.AgentConfigValidatorGetInstance()
    dockerOnlyAgentConfigEntity := entities.AgentConfigEntityFromPrimitives(entities.AgentConfigPrimitives{Docker: entities.DockerConfigPrimitives{IsEnabled: true}})
    tests.AssertEmpty(t, agentConfigValidator.GetErrors(dockerOnlyAgentConfigEntity, endpointUrl, apiToken))

    badDockerAgentConfigEntity := entities.AgentConfigEntityFromPrimitives(entities.AgentConfigPrimitives{Docker: entities.DockerConfigPrimitives{
        IsEnabled: true, SocketPath: "docker.sock", StatsIntervalSeconds: 5, LogsMaxLinesPerContainer: 9000, LogsExcludePatterns: []string{"["},
    }})
    agentConfigErrors := strings.Join(agentConfigValidator.GetErrors(badDockerAgentConfigEntity, endpointUrl, apiToken), "\n")
    for _, expectedError := range []string{
        "docker.socket_path: must be an absolute path",
        "docker.stats_interval_seconds: must be between 10 and 3600",
        "docker.logs_max_lines_per_container: must be between 1 and 5000",
        "docker.logs_exclude: [ is not a valid glob",
    } {
        tests.AssertStringContainsString(t, expectedError, agentConfigErrors)
    }
}

func getAbsolutePath() string {
    return tests.GetTempAbsolutePath()
}
