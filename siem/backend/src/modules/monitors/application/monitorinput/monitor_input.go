package monitorinput

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"

    "siem-backend/src/modules/monitors/domain/enums"
    "siem-backend/src/modules/monitors/domain/entities"
)

// MonitorInput los campos editables de un monitor, comunes al alta y a la edicion: los embeben CreateMonitorDto y
// UpdateMonitorDto. Solo primitivos. is_enabled ausente = activo; interval_seconds ausente = 60 (connections, 30; infra_versions, 21600).
type MonitorInput struct {
    agentUuid         string
    monitorType       string
    monitorName       string
    isEnabled         bool
    intervalSeconds   int
    monitorConfig     map[string]any
    warningThreshold  *float64
    criticalThreshold *float64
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
    monitorType := sharedservices.GetTrimmedString(primitives, "monitorType")
    monitorThresholdCaster := entities.MonitorThresholdCasterGetInstance()
    defaultIntervalSeconds := enums.MonitorFieldsLimitEnum.INTERVAL_SECONDS_DEFAULT
    switch monitorType {
    case enums.MonitorTypeEnum.CONNECTIONS:
        defaultIntervalSeconds = enums.MonitorFieldsLimitEnum.CONNECTIONS_INTERVAL_SECONDS_DEFAULT
    case enums.MonitorTypeEnum.INFRA_VERSIONS:
        defaultIntervalSeconds = enums.MonitorFieldsLimitEnum.INFRA_INTERVAL_SECONDS_DEFAULT
    }
    return MonitorInput{
        agentUuid:         sharedservices.GetTrimmedString(primitives, "agentUuid"),
        monitorType:       monitorType,
        monitorName:       sharedservices.GetTrimmedString(primitives, "monitorName"),
        isEnabled:         isEnabled,
        intervalSeconds:   sharedservices.GetIntOrDefault(primitives, "intervalSeconds", defaultIntervalSeconds),
        monitorConfig:     monitorConfig,
        warningThreshold:  monitorThresholdCaster.GetFloatOrNil(primitives["warningThreshold"]),
        criticalThreshold: monitorThresholdCaster.GetFloatOrNil(primitives["criticalThreshold"]),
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

func (i MonitorInput) GetIntervalSeconds() int {
    return i.intervalSeconds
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
