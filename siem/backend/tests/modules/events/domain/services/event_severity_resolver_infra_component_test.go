package services

import (
    "testing"

    "siem-backend/tests"

    "siem-backend/src/modules/events/domain/services"
)

func TestInfraComponentSeverity(t *testing.T) {
    eventSeverityResolver := services.EventSeverityResolverGetInstance()
    for caseName, testCase := range map[string]struct {
        attributes       map[string]any
        expectedSeverity string
    }{
        "no se puede inventariar":          {map[string]any{"is_unavailable": true}, "warning"},
        "expuesto que aparece":             {map[string]any{"action": "detected", "is_exposed": true, "product": "traefik"}, "info"},
        "expuesto que cambia de version":   {map[string]any{"action": "changed", "is_exposed": true, "version": "3.1.2", "previous_version": "3.0.0"}, "info"},
        "deja de estar expuesto":           {map[string]any{"action": "changed", "is_exposed": false, "previous_is_exposed": true}, "info"},
        "expuesto que desaparece":          {map[string]any{"action": "removed", "previous_is_exposed": true}, "info"},
        "expuesto en el estado de partida": {map[string]any{"action": "detected", "is_initial": true, "is_exposed": float64(1)}, "info"},
        "interno que aparece":              {map[string]any{"action": "detected", "is_exposed": false, "product": "redis"}, "debug"},
        "interno que cambia de version":    {map[string]any{"action": "changed", "is_exposed": false, "previous_is_exposed": false}, "debug"},
        "expuesto que sigue igual":         {map[string]any{"action": "present", "is_exposed": true}, "debug"},
        "sin accion":                       {map[string]any{"is_exposed": true}, "debug"},
    } {
        tests.AssertEquals(t, testCase.expectedSeverity, eventSeverityResolver.GetSeverity("infra_component", "x", 0, "", testCase.attributes), caseName)
    }
}

func TestInfraComponentGoesToInventorySourceWithItsMonitor(t *testing.T) {
    eventEntity := services.EventNormalizerGetInstance().GetEventEntityOrNil(map[string]any{
        "event_type":  "infra_component",
        "source_name": "nginx",
        "message":     "detected nginx 1.27.3 (docker web-1, exposed 0.0.0.0:443/tcp)",
        "attributes": map[string]any{
            "monitor_uuid": "mon-9", "action": "detected", "origin": "docker", "product": "nginx", "version": "1.27.3",
            "is_exposed": true, "ports": []any{"0.0.0.0:443/tcp"}, "version_source": "env:NGINX_VERSION",
        },
    }, 1, 1, "2026-11-27 10:00:00")
    tests.AssertEquals(t, "inventory", eventEntity.GetSourceType())
    tests.AssertEquals(t, "info", eventEntity.GetSeverity())
    tests.AssertEquals(t, "mon-9", eventEntity.GetMonitorUuid())
}
