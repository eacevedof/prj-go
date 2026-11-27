package entities

import (
    "slices"
    "strconv"
    "strings"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/agentconfig/domain/enums"
)

// RemoteMonitorEntity un monitor (recurso a vigilar) creado en el panel del backend, tal como llega en
// GET /api/v1/agent-config. Los umbrales no viajan: la gravedad la decide el backend. monitorName es el source_name
// de sus eventos.
type RemoteMonitorEntity struct {
    monitorUuid     string
    monitorType     string
    monitorName     string
    intervalSeconds int
    config          map[string]any
}

// RemoteMonitorEntityFromPrimitives el JSON ya decodificado (numeros como float64).
func RemoteMonitorEntityFromPrimitives(primitives map[string]any) *RemoteMonitorEntity {
    config, _ := primitives[enums.RemoteConfigKeyEnum.CONFIG].(map[string]any)
    if config == nil {
        config = map[string]any{}
    }
    intervalSeconds := sharedservices.GetInt(primitives, enums.RemoteConfigKeyEnum.INTERVAL_SECONDS)
    if intervalSeconds <= 0 {
        intervalSeconds = enums.AgentConfigDefaultEnum.MONITOR_INTERVAL_SECONDS
    }
    return &RemoteMonitorEntity{
        monitorUuid:     sharedservices.GetTrimmedString(primitives, enums.RemoteConfigKeyEnum.MONITOR_UUID),
        monitorType:     sharedservices.GetTrimmedString(primitives, enums.RemoteConfigKeyEnum.MONITOR_TYPE),
        monitorName:     sharedservices.GetTrimmedString(primitives, enums.RemoteConfigKeyEnum.MONITOR_NAME),
        intervalSeconds: intervalSeconds,
        config:          config,
    }
}

func (e *RemoteMonitorEntity) ToPrimitives() map[string]any {
    return map[string]any{
        enums.RemoteConfigKeyEnum.MONITOR_UUID:     e.monitorUuid,
        enums.RemoteConfigKeyEnum.MONITOR_TYPE:     e.monitorType,
        enums.RemoteConfigKeyEnum.MONITOR_NAME:     e.monitorName,
        enums.RemoteConfigKeyEnum.INTERVAL_SECONDS: e.intervalSeconds,
        enums.RemoteConfigKeyEnum.CONFIG:           e.config,
    }
}

func (e *RemoteMonitorEntity) GetMonitorUuid() string {
    return e.monitorUuid
}

func (e *RemoteMonitorEntity) GetMonitorType() string {
    return e.monitorType
}

func (e *RemoteMonitorEntity) GetMonitorName() string {
    return e.monitorName
}

func (e *RemoteMonitorEntity) GetIntervalSeconds() int {
    return e.intervalSeconds
}

// IsMetric cpu, memory, disk, gpu, network: los muestrea el modulo hostmetrics.
func (e *RemoteMonitorEntity) IsMetric() bool {
    return slices.Contains(enums.MonitorTypeEnum.METRIC_VALUES, e.monitorType)
}

// IsLines folder, log_pattern: se vigilan como watchers.
func (e *RemoteMonitorEntity) IsLines() bool {
    return slices.Contains(enums.MonitorTypeEnum.LINES_VALUES, e.monitorType)
}

func (e *RemoteMonitorEntity) GetConfigString(key string) string {
    return sharedservices.GetTrimmedString(e.config, key)
}

func (e *RemoteMonitorEntity) GetConfigBool(key string) bool {
    isTrue, _ := e.config[key].(bool)
    return isTrue
}

// IsConnections connections: lo muestrea el modulo connections (uno por agente).
func (e *RemoteMonitorEntity) IsConnections() bool {
    return e.monitorType == enums.MonitorTypeEnum.CONNECTIONS
}

// GetConfigStrings una lista de texto de la config (ignore_processes); sin vacios. Lo que no es una lista, vacio.
func (e *RemoteMonitorEntity) GetConfigStrings(key string) []string {
    rawItems, _ := e.config[key].([]any)
    items := []string{}
    for _, rawItem := range rawItems {
        if item := strings.TrimSpace(sharedservices.ToString(rawItem)); item != "" {
            items = append(items, item)
        }
    }
    return items
}

// GetConfigInts una lista de numeros de la config (ignore_ports; en el JSON llegan como float64).
func (e *RemoteMonitorEntity) GetConfigInts(key string) []int {
    rawItems, _ := e.config[key].([]any)
    items := []int{}
    for _, rawItem := range rawItems {
        items = append(items, sharedservices.ToInt(rawItem))
    }
    return items
}

// IsInfraVersions infra_versions: lo inventaria el modulo infraversions (uno por agente).
func (e *RemoteMonitorEntity) IsInfraVersions() bool {
    return e.monitorType == enums.MonitorTypeEnum.INFRA_VERSIONS
}

// GetConfigBoolOrTrue como GetConfigBool, pero sin la clave (o a null) es true (is_docker_included,
// is_native_included: lo normal es inventariarlo todo). Un bool vale tal cual; un texto, lo que diga strconv.ParseBool
// ("false", "0" -> false; uno que no se entiende, false); un numero, distinto de 0.
func (e *RemoteMonitorEntity) GetConfigBoolOrTrue(key string) bool {
    rawValue, hasKey := e.config[key]
    if !hasKey || rawValue == nil {
        return true
    }
    switch typedValue := rawValue.(type) {
    case bool:
        return typedValue
    case string:
        isTrue, err := strconv.ParseBool(strings.TrimSpace(typedValue))
        return err == nil && isTrue
    default:
        return sharedservices.ToInt(typedValue) != 0
    }
}
