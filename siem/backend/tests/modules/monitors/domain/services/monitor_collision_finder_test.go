package services

import (
    "testing"

    "siem-backend/tests"

    "siem-backend/src/modules/monitors/domain/entities"
    "siem-backend/src/modules/monitors/domain/services"
)

func getDiskMonitorEntity(t *testing.T, id int, agentId int, path string) *entities.MonitorEntity {
    monitorEntity, err := entities.MonitorEntityFromPrimitives(map[string]any{
        "id": id, "monitor_uuid": "mon-x", "agent_id": agentId, "monitor_type": "disk", "monitor_name": "disk",
        "config": map[string]any{"path": path},
    })
    tests.AssertNil(t, err)
    return monitorEntity
}

func TestMonitorCollisionBySameResourceAndScope(t *testing.T) {
    monitorCollisionFinder := services.MonitorCollisionFinderGetInstance()
    monitorEntities := []*entities.MonitorEntity{getDiskMonitorEntity(t, 1, 7, "/var/"), getDiskMonitorEntity(t, 2, 0, "/data")}

    // misma ruta (sin barra final) en el mismo agente: choca con el 1
    tests.AssertEquals(t, 1, monitorCollisionFinder.GetCollidingMonitorEntityOrNil(monitorEntities, 7, "disk", map[string]any{"path": "/var"}, 0).GetId())
    // al editar el propio monitor no cuenta
    tests.AssertNil(t, nilIfNilMonitor(monitorCollisionFinder.GetCollidingMonitorEntityOrNil(monitorEntities, 7, "disk", map[string]any{"path": "/var"}, 1)))
    // otro agente no choca con el de un agente, pero si con el de todos
    tests.AssertNil(t, nilIfNilMonitor(monitorCollisionFinder.GetCollidingMonitorEntityOrNil(monitorEntities, 8, "disk", map[string]any{"path": "/var"}, 0)))
    tests.AssertEquals(t, 2, monitorCollisionFinder.GetCollidingMonitorEntityOrNil(monitorEntities, 8, "disk", map[string]any{"path": "/data"}, 0).GetId())
}

// nilIfNilMonitor un *MonitorEntity nil dentro de un any no es nil: se pasa a nil sin tipo para AssertNil.
func nilIfNilMonitor(monitorEntity *entities.MonitorEntity) any {
    if monitorEntity == nil {
        return nil
    }
    return monitorEntity
}
