package updateagent

import (
    "testing"

    "siem-backend/src/modules/agents/application/updateagent"
    "siem-backend/tests"
)

// is_enabled llega como bool (JSON), numero o texto: "true" no puede desactivar el agente.
func TestIsEnabledAcceptsBoolNumberAndText(t *testing.T) {
    for _, rawIsEnabled := range []any{true, 1, 1.0, "true", "TRUE", " 1 "} {
        updateAgentDto := updateagent.UpdateAgentDtoFromPrimitives(map[string]any{"isEnabled": rawIsEnabled})
        tests.AssertEquals(t, true, updateAgentDto.IsEnabled())
    }
    for _, rawIsEnabled := range []any{false, 0, 0.0, "false", "0", "no"} {
        updateAgentDto := updateagent.UpdateAgentDtoFromPrimitives(map[string]any{"isEnabled": rawIsEnabled})
        tests.AssertEquals(t, false, updateAgentDto.IsEnabled())
    }
}

func TestIsEnabledAbsentIsEnabled(t *testing.T) {
    for _, rawIsEnabled := range []any{nil, ""} {
        updateAgentDto := updateagent.UpdateAgentDtoFromPrimitives(map[string]any{"isEnabled": rawIsEnabled})
        tests.AssertEquals(t, true, updateAgentDto.IsEnabled())
    }
    tests.AssertEquals(t, true, updateagent.UpdateAgentDtoFromPrimitives(map[string]any{}).IsEnabled())
}
