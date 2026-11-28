package monitorinput

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"

    "siem-backend/src/modules/monitors/domain/entities"
)

// MonitorInput los campos editables de un monitor, comunes al alta y a la edicion: los embeben CreateMonitorDto y
// UpdateMonitorDto. Solo primitivos. is_enabled ausente = activo; interval_seconds ausente = hasIntervalSeconds false (el
// valor por defecto de cada tipo lo decide MonitorFieldsValidator.GetDefaultIntervalSeconds).
type MonitorInput struct {
    agentUuid          string
    monitorType        string
    monitorName        string
    isEnabled          bool
    intervalSeconds    int
    hasIntervalSeconds bool
    monitorConfig      map[string]any
    warningThreshold   *float64
    criticalThreshold  *float64
}

func MonitorInputFromPrimitives(primitives map[string]any) MonitorInput {
    isEnabled := true
    if rawIsEnabled, isSet := primitives["isEnabled"]; isSet && rawIsEnabled != nil {
        isEnabled = sharedservices.ToInt(rawIsEnabled) == 1
    }
    monitorConfig, _ := primitives["config"].(map[string]any)
    if monitorConfig == nil {
        monitorConfig = map[string]any{}
    }
    monitorThresholdCaster := entities.MonitorThresholdCasterGetInstance()
    rawIntervalSeconds, isIntervalSecondsSet := primitives["intervalSeconds"]
    return MonitorInput{
        agentUuid:          sharedservices.GetTrimmedString(primitives, "agentUuid"),
        monitorType:        sharedservices.GetTrimmedString(primitives, "monitorType"),
        monitorName:        sharedservices.GetTrimmedString(primitives, "monitorName"),
        isEnabled:          isEnabled,
        intervalSeconds:    sharedservices.GetInt(primitives, "intervalSeconds"),
        hasIntervalSeconds: isIntervalSecondsSet && rawIntervalSeconds != nil,
        monitorConfig:      monitorConfig,
        warningThreshold:   monitorThresholdCaster.GetFloatOrNil(primitives["warningThreshold"]),
        criticalThreshold:  monitorThresholdCaster.GetFloatOrNil(primitives["criticalThreshold"]),
    }
}

// GetAgentUuid "" = todos los agentes del proyecto.
func (i MonitorInput) GetAgentUuid() string {
    return i.agentUuid
}

func (i MonitorInput) GetMonitorType() string {
    return i.monitorType
}

func (i MonitorInput) GetMonitorName() string {
    return i.monitorName
}

func (i MonitorInput) IsEnabled() bool {
    return i.isEnabled
}

// GetIntervalSeconds el que llega; solo vale si HasIntervalSeconds.
func (i MonitorInput) GetIntervalSeconds() int {
    return i.intervalSeconds
}

func (i MonitorInput) HasIntervalSeconds() bool {
    return i.hasIntervalSeconds
}

func (i MonitorInput) GetMonitorConfig() map[string]any {
    return i.monitorConfig
}

func (i MonitorInput) GetWarningThreshold() *float64 {
    return i.warningThreshold
}

func (i MonitorInput) GetCriticalThreshold() *float64 {
    return i.criticalThreshold
}
