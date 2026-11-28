package services

import (
    "slices"
    "strings"

    sharedservices "siem-backend/src/modules/shared/domain/services"

    "siem-backend/src/modules/monitors/domain/enums"
    "siem-backend/src/modules/monitors/domain/entities"
)

// MonitorsWithStatesBuilder junta los monitores de un proyecto con su ultimo valor en cada agente (las filas de
// GetMonitorStatesByProjectId). Lo usan la tabla de monitores de un proyecto y el listado global.
type MonitorsWithStatesBuilder struct{}

func MonitorsWithStatesBuilderGetInstance() *MonitorsWithStatesBuilder {
    return &MonitorsWithStatesBuilder{}
}

// GetMonitorsWithStates en el orden de monitorEntities. El estado se une por nombre sin distinguir mayusculas:
// monitor_name es unico en el proyecto asi y es el source_name de sus eventos.
func (b *MonitorsWithStatesBuilder) GetMonitorsWithStates(monitorEntities []*entities.MonitorEntity, stateRows []map[string]any) []entities.MonitorWithStatesPrimitives {
    statesByMonitorName := map[string][]entities.MonitorStatePrimitives{}
    for _, row := range stateRows {
        monitorName := strings.ToLower(sharedservices.GetTrimmedString(row, enums.MonitorsKeyEnum.SOURCE_NAME))
        statesByMonitorName[monitorName] = append(statesByMonitorName[monitorName], entities.MonitorStatePrimitives{
            AgentUuid:    sharedservices.GetTrimmedString(row, enums.MonitorsKeyEnum.AGENT_UUID),
            AgentName:    sharedservices.GetTrimmedString(row, enums.MonitorsKeyEnum.AGENT_NAME),
            LastEventAt:  sharedservices.GetTrimmedString(row, enums.MonitorsKeyEnum.LAST_EVENT_AT),
            LastSeverity: sharedservices.GetTrimmedString(row, enums.MonitorsKeyEnum.LAST_SEVERITY),
            LastMessage:  sharedservices.GetTrimmedString(row, enums.MonitorsKeyEnum.LAST_MESSAGE),
        })
    }

    monitors := make([]entities.MonitorWithStatesPrimitives, 0, len(monitorEntities))
    for _, monitorEntity := range monitorEntities {
        states := statesByMonitorName[strings.ToLower(monitorEntity.GetMonitorName())]
        if states == nil {
            states = []entities.MonitorStatePrimitives{}
        }
        monitors = append(monitors, entities.MonitorWithStatesPrimitives{MonitorPrimitives: monitorEntity.ToPrimitives(), States: states})
    }
    return monitors
}

// GetWithProjectSortedByName los de un proyecto con su nombre, A-Z por monitor_name sin distinguir mayusculas (la
// tabla de un proyecto los ordena por tipo; el listado global, por proyecto y nombre).
func (b *MonitorsWithStatesBuilder) GetWithProjectSortedByName(monitors []entities.MonitorWithStatesPrimitives, projectName string) []entities.MonitorWithProjectPrimitives {
    monitorsWithProject := make([]entities.MonitorWithProjectPrimitives, 0, len(monitors))
    for _, monitor := range monitors {
        monitorsWithProject = append(monitorsWithProject, entities.MonitorWithProjectPrimitives{MonitorWithStatesPrimitives: monitor, ProjectName: projectName})
    }
    slices.SortStableFunc(monitorsWithProject, func(left entities.MonitorWithProjectPrimitives, right entities.MonitorWithProjectPrimitives) int {
        return strings.Compare(strings.ToLower(left.MonitorName), strings.ToLower(right.MonitorName))
    })
    return monitorsWithProject
}
