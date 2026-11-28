package services

import (
    "net/url"
    "path"
    "path/filepath"
    "regexp"
    "slices"
    "strings"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/agentconfig/domain/enums"
    "siem-client/src/modules/agentconfig/domain/entities"
)

// AgentConfigValidator reglas de la configuracion del agente (siem-client.json + endpoint y token del .env).
// Devuelve la pila de errores (vacia = todo bien). Rangos en AgentConfigLimitEnum; la regex del nombre
// (AgentConfigPatternEnum.NAME) se compila una vez, en GetInstance.
type AgentConfigValidator struct {
    namePattern *regexp.Regexp
}

func AgentConfigValidatorGetInstance() *AgentConfigValidator {
    return &AgentConfigValidator{
        namePattern: regexp.MustCompile(enums.AgentConfigPatternEnum.NAME),
    }
}

// GetErrors la config local sola (sin config remota): ademas tiene que vigilar algo.
func (v *AgentConfigValidator) GetErrors(agentConfigEntity *entities.AgentConfigEntity, endpointUrl string, apiToken string) []string {
    agentConfigErrors := v.GetErrorsWithRemoteConfig(agentConfigEntity, endpointUrl, apiToken)
    hasNothingToWatch := len(agentConfigEntity.GetWatcherEntities()) == 0 && len(agentConfigEntity.GetScheduledCommandEntities()) == 0 &&
        !agentConfigEntity.GetDockerConfigEntity().IsEnabled()
    if hasNothingToWatch {
        agentConfigErrors = append(agentConfigErrors, enums.AgentConfigMessageEnum.NOTHING_TO_WATCH)
    }
    return agentConfigErrors
}

// GetErrorsWithRemoteConfig valida la config LOCAL (los monitores remotos los filtra RemoteMonitorsMerger). Con la
// config remota activa el agente puede no tener nada local que vigilar: lo que vigila le llega del backend.
func (v *AgentConfigValidator) GetErrorsWithRemoteConfig(agentConfigEntity *entities.AgentConfigEntity, endpointUrl string, apiToken string) []string {
    agentConfigErrors := v.getConnectionErrors(endpointUrl, apiToken)
    agentConfigErrors = append(agentConfigErrors, v.getIntervalsErrors(agentConfigEntity)...)
    agentConfigErrors = append(agentConfigErrors, v.getWatchersErrors(agentConfigEntity.GetWatcherEntities())...)
    agentConfigErrors = append(agentConfigErrors, v.getCommandsErrors(agentConfigEntity.GetScheduledCommandEntities())...)
    if !agentConfigEntity.GetDockerConfigEntity().IsEnabled() {
        return agentConfigErrors
    }
    return append(agentConfigErrors, v.getDockerErrors(agentConfigEntity.GetDockerConfigEntity())...)
}

// getDockerErrors solo con el bloque activo: apagado, sus valores no importan.
func (v *AgentConfigValidator) getDockerErrors(dockerConfigEntity *entities.DockerConfigEntity) []string {
    errors := []string{}
    if !strings.HasPrefix(dockerConfigEntity.GetSocketPath(), enums.AgentConfigPatternEnum.ABSOLUTE_PATH_PREFIX) {
        errors = append(errors, enums.AgentConfigMessageEnum.DOCKER_SOCKET_PATH_MUST_BE_ABSOLUTE)
    }
    for _, rule := range []struct {
        key      string
        value    int
        minValue int
        maxValue int
    }{
        {
            enums.AgentConfigKeyEnum.STATS_INTERVAL_SECONDS, dockerConfigEntity.GetStatsIntervalSeconds(),
            enums.AgentConfigLimitEnum.MIN_DOCKER_STATS_INTERVAL_SECONDS, enums.AgentConfigLimitEnum.MAX_DOCKER_STATS_INTERVAL_SECONDS,
        },
        {
            enums.AgentConfigKeyEnum.LOGS_MAX_LINES_PER_CONTAINER, dockerConfigEntity.GetLogsMaxLinesPerContainer(),
            enums.AgentConfigLimitEnum.MIN_DOCKER_LOGS_MAX_LINES_PER_CONTAINER, enums.AgentConfigLimitEnum.MAX_DOCKER_LOGS_MAX_LINES_PER_CONTAINER,
        },
    } {
        if rule.value < rule.minValue || rule.value > rule.maxValue {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.DOCKER_X_MUST_BE_BETWEEN_X_AND_X, rule.key, rule.minValue, rule.maxValue))
        }
    }
    for key, patterns := range map[string][]string{
        enums.AgentConfigKeyEnum.LOGS_INCLUDE: dockerConfigEntity.GetLogsIncludePatterns(),
        enums.AgentConfigKeyEnum.LOGS_EXCLUDE: dockerConfigEntity.GetLogsExcludePatterns(),
    } {
        for _, pattern := range patterns {
            if _, err := path.Match(pattern, enums.AgentConfigPatternEnum.GLOB_PROBE); err != nil {
                errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.DOCKER_X_PATTERN_X_IS_NOT_VALID, key, pattern))
            }
        }
    }
    return errors
}

func (v *AgentConfigValidator) getConnectionErrors(endpointUrl string, apiToken string) []string {
    errors := []string{}
    parsedUrl, err := url.Parse(endpointUrl)
    isHttpScheme := err == nil && (parsedUrl.Scheme == enums.AgentConfigPatternEnum.HTTP_SCHEME || parsedUrl.Scheme == enums.AgentConfigPatternEnum.HTTPS_SCHEME)
    if !isHttpScheme || parsedUrl.Host == "" {
        errors = append(errors, enums.AgentConfigMessageEnum.ENDPOINT_URL_IS_NOT_VALID)
    }
    if apiToken == "" {
        errors = append(errors, enums.AgentConfigMessageEnum.API_TOKEN_IS_REQUIRED)
    }
    return errors
}

func (v *AgentConfigValidator) getIntervalsErrors(agentConfigEntity *entities.AgentConfigEntity) []string {
    errors := []string{}
    for _, rule := range []struct {
        key      string
        value    int
        minValue int
        maxValue int
    }{
        {
            enums.AgentConfigKeyEnum.COLLECT_INTERVAL_SECONDS, agentConfigEntity.GetCollectIntervalSeconds(),
            enums.AgentConfigLimitEnum.MIN_INTERVAL_SECONDS, enums.AgentConfigLimitEnum.MAX_INTERVAL_SECONDS,
        },
        {
            enums.AgentConfigKeyEnum.SEND_INTERVAL_SECONDS, agentConfigEntity.GetSendIntervalSeconds(),
            enums.AgentConfigLimitEnum.MIN_INTERVAL_SECONDS, enums.AgentConfigLimitEnum.MAX_INTERVAL_SECONDS,
        },
        {
            enums.AgentConfigKeyEnum.HEARTBEAT_INTERVAL_SECONDS, agentConfigEntity.GetHeartbeatIntervalSeconds(),
            enums.AgentConfigLimitEnum.MIN_HEARTBEAT_INTERVAL_SECONDS, enums.AgentConfigLimitEnum.MAX_INTERVAL_SECONDS,
        },
        {
            enums.AgentConfigKeyEnum.MAX_EVENTS_PER_BATCH, agentConfigEntity.GetMaxEventsPerBatch(),
            enums.AgentConfigLimitEnum.MIN_EVENTS_PER_BATCH, enums.AgentConfigLimitEnum.MAX_EVENTS_PER_BATCH,
        },
        {
            enums.AgentConfigKeyEnum.MAX_SPOOL_BATCHES, agentConfigEntity.GetMaxSpoolBatches(),
            enums.AgentConfigLimitEnum.MIN_SPOOL_BATCHES, enums.AgentConfigLimitEnum.MAX_SPOOL_BATCHES,
        },
    } {
        if rule.value < rule.minValue || rule.value > rule.maxValue {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.X_MUST_BE_BETWEEN_X_AND_X, rule.key, rule.minValue, rule.maxValue))
        }
    }
    return errors
}

func (v *AgentConfigValidator) getWatchersErrors(watcherEntities []*entities.WatcherEntity) []string {
    errors := []string{}
    names := []string{}
    for _, watcherEntity := range watcherEntities {
        name := watcherEntity.GetName()
        if !v.namePattern.MatchString(name) {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.X_NAME_IS_NOT_VALID, enums.AgentConfigKeyEnum.WATCHERS))
        } else if slices.Contains(names, name) {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.X_NAME_X_IS_DUPLICATED, enums.AgentConfigKeyEnum.WATCHERS, name))
        }
        names = append(names, name)

        if !filepath.IsAbs(watcherEntity.GetPath()) {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.WATCHER_X_PATH_MUST_BE_ABSOLUTE, name))
        }
        if _, err := filepath.Match(watcherEntity.GetPattern(), enums.AgentConfigPatternEnum.GLOB_PROBE); err != nil {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.WATCHER_X_PATTERN_IS_NOT_VALID, name))
        }
        if !slices.Contains(enums.WatcherStartAtEnum.VALUES, watcherEntity.GetStartAt()) {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.WATCHER_X_START_AT_IS_NOT_VALID, name))
        }
        if !watcherEntity.IsMatchValid() {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.WATCHER_X_MATCH_IS_NOT_VALID, name))
        }
        if severity := watcherEntity.GetSeverity(); severity != "" && !slices.Contains(enums.LogSeverityEnum.VALUES, severity) {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.WATCHER_X_SEVERITY_IS_NOT_VALID, name))
        }
    }
    return errors
}

func (v *AgentConfigValidator) getCommandsErrors(scheduledCommandEntities []*entities.ScheduledCommandEntity) []string {
    errors := []string{}
    names := []string{}
    for _, scheduledCommandEntity := range scheduledCommandEntities {
        name := scheduledCommandEntity.GetName()
        if !v.namePattern.MatchString(name) {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.X_NAME_IS_NOT_VALID, enums.AgentConfigKeyEnum.COMMANDS))
        } else if slices.Contains(names, name) {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.X_NAME_X_IS_DUPLICATED, enums.AgentConfigKeyEnum.COMMANDS, name))
        }
        names = append(names, name)

        if scheduledCommandEntity.GetCommandLine() == "" {
            errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.COMMAND_X_COMMAND_IS_REQUIRED, name))
        }
        for _, rule := range []struct {
            key      string
            value    int
            minValue int
            maxValue int
        }{
            {
                enums.AgentConfigKeyEnum.INTERVAL_SECONDS, scheduledCommandEntity.GetIntervalSeconds(),
                enums.AgentConfigLimitEnum.MIN_COMMAND_INTERVAL_SECONDS, enums.AgentConfigLimitEnum.MAX_COMMAND_INTERVAL_SECONDS,
            },
            {
                enums.AgentConfigKeyEnum.TIMEOUT_SECONDS, scheduledCommandEntity.GetTimeoutSeconds(),
                enums.AgentConfigLimitEnum.MIN_COMMAND_TIMEOUT_SECONDS, enums.AgentConfigLimitEnum.MAX_COMMAND_TIMEOUT_SECONDS,
            },
        } {
            if rule.value < rule.minValue || rule.value > rule.maxValue {
                errors = append(errors, sharedservices.Tr(enums.AgentConfigMessageEnum.COMMAND_X_X_MUST_BE_BETWEEN_X_AND_X, name, rule.key, rule.minValue, rule.maxValue))
            }
        }
    }
    return errors
}
