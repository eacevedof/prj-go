package getprojectmonitors

import "siem-backend/src/modules/monitors/domain/entities"

// MonitorWithStatesPrimitives vive en el dominio (lo comparte el listado global): alias.
type MonitorWithStatesPrimitives = entities.MonitorWithStatesPrimitives

// GetProjectMonitorsPrimitives lo que devuelve la API.
type GetProjectMonitorsPrimitives struct {
    Monitors []MonitorWithStatesPrimitives `json:"monitors"`
}

type GetProjectMonitorsResultDto struct {
    monitors []MonitorWithStatesPrimitives
}

func GetProjectMonitorsResultDtoFromPrimitives(primitives map[string]any) *GetProjectMonitorsResultDto {
    monitors, _ := primitives["monitors"].([]MonitorWithStatesPrimitives)
    if monitors == nil {
        monitors = []MonitorWithStatesPrimitives{}
    }
    return &GetProjectMonitorsResultDto{monitors: monitors}
}

func (d *GetProjectMonitorsResultDto) ToArray() GetProjectMonitorsPrimitives {
    return GetProjectMonitorsPrimitives{Monitors: d.monitors}
}
