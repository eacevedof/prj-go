package entities

import (
    "testing"

    "siem-client/tests"

    "siem-client/src/modules/agentconfig/domain/enums"
    "siem-client/src/modules/agentconfig/domain/entities"
)

func TestDockerDefaultsWithEveryFeatureOn(t *testing.T) {
    dockerConfigEntity := entities.DockerConfigEntityFromPrimitives(entities.DockerConfigPrimitives{IsEnabled: true})
    tests.AssertEquals(t, "/var/run/docker.sock", dockerConfigEntity.GetSocketPath())
    tests.AssertEquals(t, true, dockerConfigEntity.IsStatsEnabled())
    tests.AssertEquals(t, true, dockerConfigEntity.IsEventsEnabled())
    tests.AssertEquals(t, true, dockerConfigEntity.IsLogsEnabled())
    tests.AssertEquals(t, enums.AgentConfigDefaultEnum.DOCKER_STATS_INTERVAL_SECONDS, dockerConfigEntity.GetStatsIntervalSeconds())
    tests.AssertEquals(t, []string{"*"}, dockerConfigEntity.GetLogsIncludePatterns())
}

func TestDockerDisabledTurnsEveryFeatureOff(t *testing.T) {
    dockerConfigEntity := entities.DockerConfigEntityFromPrimitives(entities.DockerConfigPrimitives{})
    tests.AssertEquals(t, false, dockerConfigEntity.IsStatsEnabled())
    tests.AssertEquals(t, false, dockerConfigEntity.IsLogsEnabled())
}

func TestDockerFeatureCanBeTurnedOffAlone(t *testing.T) {
    isOff := false
    dockerConfigEntity := entities.DockerConfigEntityFromPrimitives(entities.DockerConfigPrimitives{IsEnabled: true, IsLogsEnabled: &isOff})
    tests.AssertEquals(t, false, dockerConfigEntity.IsLogsEnabled())
    tests.AssertEquals(t, true, dockerConfigEntity.IsStatsEnabled())
}

func TestContainerLogsIncludeAndExclude(t *testing.T) {
    dockerConfigEntity := entities.DockerConfigEntityFromPrimitives(entities.DockerConfigPrimitives{
        IsEnabled: true, LogsIncludePatterns: []string{"cont-*"}, LogsExcludePatterns: []string{"cont-siem-*"},
    })
    tests.AssertEquals(t, true, dockerConfigEntity.IsContainerLogged("cont-web"))
    tests.AssertEquals(t, false, dockerConfigEntity.IsContainerLogged("cont-siem-backend-app"))
    tests.AssertEquals(t, false, dockerConfigEntity.IsContainerLogged("redis"))
}
