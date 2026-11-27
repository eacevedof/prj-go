package services

import (
    "strings"
    "testing"

    "siem-backend/tests"

    "siem-backend/src/modules/monitors/domain/services"
)

func TestInfraVersionsConfigDefaultsToDockerAndNative(t *testing.T) {
    monitorFieldsValidator := services.MonitorFieldsValidatorGetInstance()
    tests.AssertEquals(t,
        map[string]any{"is_docker_included": true, "is_native_included": true},
        monitorFieldsValidator.GetNormalizedConfig("infra_versions", map[string]any{"bogus": 1}),
    )
    // como llega del panel (bool) o como texto/numero (0/1)
    tests.AssertEquals(t,
        map[string]any{"is_docker_included": false, "is_native_included": true},
        monitorFieldsValidator.GetNormalizedConfig("infra_versions", map[string]any{"is_docker_included": false, "is_native_included": float64(1)}),
    )
    tests.AssertEquals(t,
        map[string]any{"is_docker_included": true, "is_native_included": false},
        monitorFieldsValidator.GetNormalizedConfig("infra_versions", map[string]any{"is_docker_included": "1", "is_native_included": "0"}),
    )
}

func TestValidInfraVersionsMonitorIgnoresThresholds(t *testing.T) {
    monitorFieldsValidator := services.MonitorFieldsValidatorGetInstance()
    tests.AssertEmpty(t, monitorFieldsValidator.GetErrors(
        "versiones", "infra_versions", 21600, map[string]any{}, getThreshold(500), getThreshold(1),
    ))
    tests.AssertEmpty(t, monitorFieldsValidator.GetErrors("versiones", "infra_versions", 300, map[string]any{}, nil, nil))
    tests.AssertEmpty(t, monitorFieldsValidator.GetErrors("versiones", "infra_versions", 86400, map[string]any{}, nil, nil))
}

func TestInfraVersionsIntervalIsAtLeast5Minutes(t *testing.T) {
    monitorFieldsValidator := services.MonitorFieldsValidatorGetInstance()
    errors := strings.Join(monitorFieldsValidator.GetErrors("versiones", "infra_versions", 60, map[string]any{}, nil, nil), "\n")
    tests.AssertStringContainsString(t, "interval_seconds: must be between 300 and 86400 for infra_versions", errors)
    errors = strings.Join(monitorFieldsValidator.GetErrors("versiones", "infra_versions", 90000, map[string]any{}, nil, nil), "\n")
    tests.AssertStringContainsString(t, "interval_seconds: must be between 10 and 86400", errors)
}

func TestInfraVersionsIsOnePerAgent(t *testing.T) {
    monitorResourceKeyer := services.MonitorResourceKeyerGetInstance()
    tests.AssertEquals(t,
        monitorResourceKeyer.GetResourceKey("infra_versions", map[string]any{"is_docker_included": true, "is_native_included": true}),
        monitorResourceKeyer.GetResourceKey("infra_versions", map[string]any{"is_docker_included": false, "is_native_included": true}),
    )
}
