package entities

import (
    "testing"

    "siem-backend/tests"

    "siem-backend/src/modules/cves/domain/entities"
)

func TestComponentKeyIsTheSameAsTheAgentOne(t *testing.T) {
    dockerComponent := entities.InfraComponentEntityFromEventAttributes(1, 2, map[string]any{
        "origin": "docker", "product": "Redis", "version": "7.4.12", "name": "cont-redis", "is_exposed": true,
        "ports": []any{"0.0.0.0:6379->6379/tcp", " "},
    }, "2026-11-27 10:00:00")
    tests.AssertEquals(t, "docker|cont-redis|redis", dockerComponent.GetComponentKey())
    tests.AssertEquals(t, true, dockerComponent.IsExposed())
    tests.AssertEquals(t, []string{"0.0.0.0:6379->6379/tcp"}, dockerComponent.GetPorts())

    nativeComponent := entities.InfraComponentEntityFromEventAttributes(1, 2, map[string]any{
        "origin": "native", "product": "mariadb", "name": "mysqld", "exe": "/usr/sbin/mysqld", "is_exposed": float64(0),
    }, "2026-11-27 10:00:00")
    tests.AssertEquals(t, "native|/usr/sbin/mysqld|mariadb", nativeComponent.GetComponentKey())
    tests.AssertEquals(t, false, nativeComponent.IsExposed())

    tests.AssertEquals(t, false, entities.InfraComponentEntityFromEventAttributes(1, 2, map[string]any{"origin": "docker"}, "").IsValid())
}
