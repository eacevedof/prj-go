package getallagents

import sharedservices "siem-backend/src/modules/shared/domain/services"

// GetAllAgentsPrimitives la respuesta de GET /api/v1/agents (claves en este orden).
type GetAllAgentsPrimitives struct {
    ServerNow string           `json:"server_now"`
    Agents    []map[string]any `json:"agents"`
}

type GetAllAgentsResultDto struct {
    // la hora del servidor con la que se ha calculado agent_status
    serverNow string
    // un map por agente: los mismos campos que en el detalle de un proyecto (sin sources) + project_uuid y project_name
    agents []map[string]any
}

func GetAllAgentsResultDtoFromPrimitives(primitives map[string]any) *GetAllAgentsResultDto {
    agents, _ := primitives["agents"].([]map[string]any)
    if agents == nil {
        agents = []map[string]any{}
    }
    return &GetAllAgentsResultDto{serverNow: sharedservices.GetTrimmedString(primitives, "serverNow"), agents: agents}
}

func (d *GetAllAgentsResultDto) ToArray() GetAllAgentsPrimitives {
    return GetAllAgentsPrimitives{ServerNow: d.serverNow, Agents: d.agents}
}
