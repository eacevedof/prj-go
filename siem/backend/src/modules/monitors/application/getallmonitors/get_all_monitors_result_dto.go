package getallmonitors

import "siem-backend/src/modules/monitors/domain/entities"

// GetAllMonitorsPrimitives lo que devuelve la API.
type GetAllMonitorsPrimitives struct {
    Monitors []entities.MonitorWithProjectPrimitives `json:"monitors"`
}

type GetAllMonitorsResultDto struct {
    // cada monitor con su ultimo valor por agente y el nombre de su proyecto
    monitors []entities.MonitorWithProjectPrimitives
}

func GetAllMonitorsResultDtoFromPrimitives(primitives map[string]any) *GetAllMonitorsResultDto {
    monitors, _ := primitives["monitors"].([]entities.MonitorWithProjectPrimitives)
    if monitors == nil {
        monitors = []entities.MonitorWithProjectPrimitives{}
    }
    return &GetAllMonitorsResultDto{monitors: monitors}
}

func (d *GetAllMonitorsResultDto) ToArray() GetAllMonitorsPrimitives {
    return GetAllMonitorsPrimitives{Monitors: d.monitors}
}
