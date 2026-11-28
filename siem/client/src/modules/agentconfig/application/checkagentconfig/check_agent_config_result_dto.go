package checkagentconfig

import (
    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/agentconfig/domain/entities"
)

// CheckAgentConfigPrimitives lo que imprime config-check (el token nunca: solo si esta puesto). config = la local
// (siem-client.json con defaults) mas los watchers que salen de monitores folder / log_pattern del panel;
// metric_monitors = los monitores cpu, memory, disk, gpu y network; connections_monitor = el monitor connections (null
// si no hay); infra_versions_monitor = el monitor infra_versions (null si no hay); remote_config_warnings =
// monitores ignorados.
type CheckAgentConfigPrimitives struct {
    ConfigPath            string                         `json:"config_path"`
    EndpointUrl           string                         `json:"endpoint_url"`
    HasApiToken           bool                           `json:"has_api_token"`
    IsRemoteConfigEnabled bool                           `json:"is_remote_config_enabled"`
    Config                entities.AgentConfigPrimitives `json:"config"`
    MetricMonitors        []map[string]any               `json:"metric_monitors"`
    ConnectionsMonitor    map[string]any                 `json:"connections_monitor"`
    InfraVersionsMonitor  map[string]any                 `json:"infra_versions_monitor"`
    RemoteConfigWarnings  []string                       `json:"remote_config_warnings"`
}

// CheckAgentConfigResultDto ademas de lo que imprime config-check, el resumen que pinta agent-run al arrancar (app,
// version, cuantos watchers, comandos y metricas, que esta activo y los intervalos), ya calculado por el servicio.
type CheckAgentConfigResultDto struct {
    configPath            string
    endpointUrl           string
    hasApiToken           bool
    isRemoteConfigEnabled bool
    agentConfig           entities.AgentConfigPrimitives
    metricMonitors        []map[string]any
    connectionsMonitor    map[string]any
    infraVersionsMonitor  map[string]any
    remoteConfigWarnings  []string

    appName                string
    appVersion             string
    watchersCount          int
    commandsCount          int
    metricMonitorsCount    int
    isConnectionsEnabled   bool
    isInfraVersionsEnabled bool
    isDockerEnabled        bool
    collectIntervalSeconds int
    sendIntervalSeconds    int
}

func CheckAgentConfigResultDtoFromPrimitives(primitives map[string]any) *CheckAgentConfigResultDto {
    agentConfig, _ := primitives["agentConfig"].(entities.AgentConfigPrimitives)
    metricMonitors, _ := primitives["metricMonitors"].([]map[string]any)
    if metricMonitors == nil {
        metricMonitors = []map[string]any{}
    }
    connectionsMonitor, _ := primitives["connectionsMonitor"].(map[string]any)
    infraVersionsMonitor, _ := primitives["infraVersionsMonitor"].(map[string]any)
    remoteConfigWarnings, _ := primitives["remoteConfigWarnings"].([]string)
    if remoteConfigWarnings == nil {
        remoteConfigWarnings = []string{}
    }
    return &CheckAgentConfigResultDto{
        configPath:            sharedservices.GetTrimmedString(primitives, "configPath"),
        endpointUrl:           sharedservices.GetTrimmedString(primitives, "endpointUrl"),
        hasApiToken:           sharedservices.GetInt(primitives, "hasApiToken") == 1,
        isRemoteConfigEnabled: sharedservices.GetInt(primitives, "isRemoteConfigEnabled") == 1,
        agentConfig:           agentConfig,
        metricMonitors:        metricMonitors,
        connectionsMonitor:    connectionsMonitor,
        infraVersionsMonitor:  infraVersionsMonitor,
        remoteConfigWarnings:  remoteConfigWarnings,

        appName:                sharedservices.GetTrimmedString(primitives, "appName"),
        appVersion:             sharedservices.GetTrimmedString(primitives, "appVersion"),
        watchersCount:          sharedservices.GetInt(primitives, "watchersCount"),
        commandsCount:          sharedservices.GetInt(primitives, "commandsCount"),
        metricMonitorsCount:    sharedservices.GetInt(primitives, "metricMonitorsCount"),
        isConnectionsEnabled:   sharedservices.GetInt(primitives, "isConnectionsEnabled") == 1,
        isInfraVersionsEnabled: sharedservices.GetInt(primitives, "isInfraVersionsEnabled") == 1,
        isDockerEnabled:        sharedservices.GetInt(primitives, "isDockerEnabled") == 1,
        collectIntervalSeconds: sharedservices.GetInt(primitives, "collectIntervalSeconds"),
        sendIntervalSeconds:    sharedservices.GetInt(primitives, "sendIntervalSeconds"),
    }
}

func (d *CheckAgentConfigResultDto) GetAppName() string {
    return d.appName
}

func (d *CheckAgentConfigResultDto) GetAppVersion() string {
    return d.appVersion
}

// IsInfraVersionsEnabled hay un monitor infra_versions en la config remota.
func (d *CheckAgentConfigResultDto) IsInfraVersionsEnabled() bool {
    return d.isInfraVersionsEnabled
}

// IsConnectionsEnabled hay un monitor connections en la config remota.
func (d *CheckAgentConfigResultDto) IsConnectionsEnabled() bool {
    return d.isConnectionsEnabled
}

func (d *CheckAgentConfigResultDto) GetCollectIntervalSeconds() int {
    return d.collectIntervalSeconds
}

func (d *CheckAgentConfigResultDto) GetSendIntervalSeconds() int {
    return d.sendIntervalSeconds
}

func (d *CheckAgentConfigResultDto) GetWatchersCount() int {
    return d.watchersCount
}

func (d *CheckAgentConfigResultDto) GetCommandsCount() int {
    return d.commandsCount
}

func (d *CheckAgentConfigResultDto) GetMetricMonitorsCount() int {
    return d.metricMonitorsCount
}

func (d *CheckAgentConfigResultDto) GetRemoteConfigWarnings() []string {
    return d.remoteConfigWarnings
}

func (d *CheckAgentConfigResultDto) GetEndpointUrl() string {
    return d.endpointUrl
}

func (d *CheckAgentConfigResultDto) IsDockerEnabled() bool {
    return d.isDockerEnabled
}

func (d *CheckAgentConfigResultDto) IsRemoteConfigEnabled() bool {
    return d.isRemoteConfigEnabled
}

func (d *CheckAgentConfigResultDto) ToArray() CheckAgentConfigPrimitives {
    return CheckAgentConfigPrimitives{
        ConfigPath:            d.configPath,
        EndpointUrl:           d.endpointUrl,
        HasApiToken:           d.hasApiToken,
        IsRemoteConfigEnabled: d.isRemoteConfigEnabled,
        Config:                d.agentConfig,
        MetricMonitors:        d.metricMonitors,
        ConnectionsMonitor:    d.connectionsMonitor,
        InfraVersionsMonitor:  d.infraVersionsMonitor,
        RemoteConfigWarnings:  d.remoteConfigWarnings,
    }
}
