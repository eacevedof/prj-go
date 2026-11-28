package services

import (
    "siem-backend/src/modules/monitors/domain/entities"
)

// MonitorCollisionFinder la regla de monitores repetidos: dos monitores del mismo tipo chocan si vigilan el mismo
// recurso (MonitorResourceKeyer) en un agente que aplicaria los dos. agentId 0 = de todos los agentes: choca con
// cualquier monitor del proyecto; uno de un agente choca con los de ese agente y con los de todos.
type MonitorCollisionFinder struct {
    monitorResourceKeyer *MonitorResourceKeyer
}

func MonitorCollisionFinderGetInstance() *MonitorCollisionFinder {
    return &MonitorCollisionFinder{monitorResourceKeyer: MonitorResourceKeyerGetInstance()}
}

// GetCollidingMonitorEntityOrNil el primer monitor del proyecto con el que chocaria el nuevo o editado; nil si ninguno.
// excludedMonitorId: el propio monitor al editar (0 en el alta).
func (f *MonitorCollisionFinder) GetCollidingMonitorEntityOrNil(
    monitorEntities []*entities.MonitorEntity, agentId int, monitorType string, normalizedConfig map[string]any, excludedMonitorId int,
) *entities.MonitorEntity {
    resourceKey := f.monitorResourceKeyer.GetResourceKey(monitorType, normalizedConfig)
    for _, monitorEntity := range monitorEntities {
        if monitorEntity.GetId() == excludedMonitorId || monitorEntity.GetMonitorType() != monitorType {
            continue
        }
        isSameScope := agentId == 0 || monitorEntity.GetAgentId() == 0 || monitorEntity.GetAgentId() == agentId
        if isSameScope && f.monitorResourceKeyer.GetResourceKey(monitorType, monitorEntity.GetConfig()) == resourceKey {
            return monitorEntity
        }
    }
    return nil
}
