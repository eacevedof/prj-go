package entities

import (
    "testing"

    "siem-backend/tests"

    "siem-backend/src/modules/monitors/domain/entities"
)

func TestStoredConfigThatIsNotAJsonObjectIsAnError(t *testing.T) {
    monitorPrimitives := map[string]any{"id": 1, "monitor_uuid": "mon-1", "monitor_type": "cpu", "monitor_name": "cpu"}

    for _, emptyConfig := range []any{nil, "", "null", "{}"} {
        monitorPrimitives["config"] = emptyConfig
        monitorEntity, err := entities.MonitorEntityFromPrimitives(monitorPrimitives)
        tests.AssertNil(t, err)
        tests.AssertEquals(t, 0, len(monitorEntity.GetConfig()))
    }

    for _, corruptConfig := range []any{"{\"path\":", "[1, 2]", []byte("not json")} {
        monitorPrimitives["config"] = corruptConfig
        _, err := entities.MonitorEntityFromPrimitives(monitorPrimitives)
        tests.AssertNotEquals(t, nil, err)
    }
}
