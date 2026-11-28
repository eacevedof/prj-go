package checkagentconfig

import (
    "siem-client/src/modules/shared/infrastructure/repositories/configuration"

    "siem-client/src/modules/agentconfig/infrastructure/traits"
)

// CheckAgentConfigService valida la configuracion completa del agente y la devuelve con los defaults aplicados. Lo
// usan ./console config-check y el arranque de agent-run (si no vale, el agente no arranca).
type CheckAgentConfigService struct {
    traits.AgentConfigLoaderTrait

    environmentReaderRawRepository *configuration.EnvironmentReaderRawRepository

    checkAgentConfigDto *CheckAgentConfigDto
}

func CheckAgentConfigServiceGetInstance() *CheckAgentConfigService {
    return &CheckAgentConfigService{
        AgentConfigLoaderTrait:         traits.NewAgentConfigLoaderTrait(),
        environmentReaderRawRepository: configuration.GetInstance(),
    }
}

// Invoke error: *AgentConfigException (400, 404).
func (s *CheckAgentConfigService) Invoke(checkAgentConfigDto *CheckAgentConfigDto) (*CheckAgentConfigResultDto, error) {
    s.checkAgentConfigDto = checkAgentConfigDto

    agentConfigEntity, err := s.GetValidAgentConfigEntityOrFail()
    if err != nil {
        return nil, err
    }

    metricMonitors := []map[string]any{}
    for _, metricMonitorEntity := range agentConfigEntity.GetMetricMonitorEntities() {
        metricMonitors = append(metricMonitors, metricMonitorEntity.ToPrimitives())
    }
    // nil en el JSON de config-check = sin monitor connections
    var connectionsMonitor map[string]any
    isConnectionsEnabled := 0
    if connectionsMonitorEntity := agentConfigEntity.GetConnectionsMonitorEntityOrNil(); connectionsMonitorEntity != nil {
        connectionsMonitor = connectionsMonitorEntity.ToPrimitives()
        isConnectionsEnabled = 1
    }
    // nil en el JSON de config-check = sin monitor infra_versions
    var infraVersionsMonitor map[string]any
    isInfraVersionsEnabled := 0
    if infraVersionsMonitorEntity := agentConfigEntity.GetInfraVersionsMonitorEntityOrNil(); infraVersionsMonitorEntity != nil {
        infraVersionsMonitor = infraVersionsMonitorEntity.ToPrimitives()
        isInfraVersionsEnabled = 1
    }
    isRemoteConfigEnabled := 0
    if s.IsRemoteConfigEnabled() {
        isRemoteConfigEnabled = 1
    }
    hasApiToken := 0
    if s.GetSiemApiToken() != "" {
        hasApiToken = 1
    }
    isDockerEnabled := 0
    if agentConfigEntity.GetDockerConfigEntity().IsEnabled() {
        isDockerEnabled = 1
    }
    return CheckAgentConfigResultDtoFromPrimitives(map[string]any{
        "configPath":            s.GetConfigPath(),
        "endpointUrl":           s.GetSiemEndpointUrl(),
        "hasApiToken":           hasApiToken,
        "agentConfig":           agentConfigEntity.ToPrimitives(),
        "isRemoteConfigEnabled": isRemoteConfigEnabled,
        "metricMonitors":        metricMonitors,
        "connectionsMonitor":    connectionsMonitor,
        "infraVersionsMonitor":  infraVersionsMonitor,
        "remoteConfigWarnings":  agentConfigEntity.GetRemoteConfigWarnings(),

        "appName":                s.environmentReaderRawRepository.GetAppName(),
        "appVersion":             s.environmentReaderRawRepository.GetAppVersion(),
        "watchersCount":          len(agentConfigEntity.GetWatcherEntities()),
        "commandsCount":          len(agentConfigEntity.GetScheduledCommandEntities()),
        "metricMonitorsCount":    len(metricMonitors),
        "isConnectionsEnabled":   isConnectionsEnabled,
        "isInfraVersionsEnabled": isInfraVersionsEnabled,
        "isDockerEnabled":        isDockerEnabled,
        "collectIntervalSeconds": agentConfigEntity.GetCollectIntervalSeconds(),
        "sendIntervalSeconds":    agentConfigEntity.GetSendIntervalSeconds(),
    }), nil
}
