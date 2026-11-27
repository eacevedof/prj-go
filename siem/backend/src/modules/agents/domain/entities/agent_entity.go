package entities

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"

    "siem-backend/src/modules/agents/domain/enums"
)

const (
    AGENT_UUID_PREFIX                  = "agent-"
    DEFAULT_HEARTBEAT_INTERVAL_SECONDS = 60
)

// AgentPrimitives representacion publica: ni ids internos ni el hash del token.
type AgentPrimitives struct {
    AgentUuid                string `json:"agent_uuid"`
    AgentName                string `json:"agent_name"`
    HeartbeatIntervalSeconds int    `json:"heartbeat_interval_seconds"`
    IsEnabled                bool   `json:"is_enabled"`
    HostName                 string `json:"host_name"`
    HostOs                   string `json:"host_os"`
    HostIp                   string `json:"host_ip"`
    ClientVersion            string `json:"client_version"`
    ClientPath               string `json:"client_path"`
    LastSeenAt               string `json:"last_seen_at"`
    CreatedAt                string `json:"created_at"`
    UpdatedAt                string `json:"updated_at"`
}

// AgentWithApiTokenPrimitives el agente + su api_token en claro (solo en el alta y al renovarlo) y a donde tiene que
// enviar (la url de ingesta que va en su .env).
type AgentWithApiTokenPrimitives struct {
    AgentPrimitives
    ApiToken    string `json:"api_token"`
    EndpointUrl string `json:"endpoint_url"`
}

type AgentEntity struct {
    id                       int
    projectId                int
    agentUuid                string
    agentName                string
    apiTokenHash             string
    heartbeatIntervalSeconds int
    isEnabled                bool
    hostName                 string
    hostOs                   string
    hostIp                   string
    clientVersion            string
    clientPath               string
    lastSeenAt               string
    createdAt                string
    updatedAt                string
}

// AgentEntityFromPrimitives desde una fila de la tabla agents (columnas en snake_case). Las lecturas no traen
// api_token_hash: solo lo informa el alta.
func AgentEntityFromPrimitives(primitives map[string]any) *AgentEntity {
    return &AgentEntity{
        id:                       sharedservices.GetInt(primitives, enums.AgentsKeyEnum.ID),
        projectId:                sharedservices.GetInt(primitives, enums.AgentsKeyEnum.PROJECT_ID),
        agentUuid:                sharedservices.GetTrimmedString(primitives, enums.AgentsKeyEnum.AGENT_UUID),
        agentName:                sharedservices.GetTrimmedString(primitives, enums.AgentsKeyEnum.AGENT_NAME),
        apiTokenHash:             sharedservices.GetTrimmedString(primitives, enums.AgentsKeyEnum.API_TOKEN_HASH),
        heartbeatIntervalSeconds: sharedservices.GetIntOrDefault(primitives, enums.AgentsKeyEnum.HEARTBEAT_INTERVAL_SECONDS, DEFAULT_HEARTBEAT_INTERVAL_SECONDS),
        isEnabled:                sharedservices.GetIntOrDefault(primitives, enums.AgentsKeyEnum.IS_ENABLED, 1) == 1,
        hostName:                 sharedservices.GetTrimmedString(primitives, enums.AgentsKeyEnum.HOST_NAME),
        hostOs:                   sharedservices.GetTrimmedString(primitives, enums.AgentsKeyEnum.HOST_OS),
        hostIp:                   sharedservices.GetTrimmedString(primitives, enums.AgentsKeyEnum.HOST_IP),
        clientVersion:            sharedservices.GetTrimmedString(primitives, enums.AgentsKeyEnum.CLIENT_VERSION),
        clientPath:               sharedservices.GetTrimmedString(primitives, enums.AgentsKeyEnum.CLIENT_PATH),
        lastSeenAt:               sharedservices.GetTrimmedString(primitives, enums.AgentsKeyEnum.LAST_SEEN_AT),
        createdAt:                sharedservices.GetTrimmedString(primitives, enums.AgentsKeyEnum.CREATED_AT),
        updatedAt:                sharedservices.GetTrimmedString(primitives, enums.AgentsKeyEnum.UPDATED_AT),
    }
}

func (e *AgentEntity) ToPrimitives() AgentPrimitives {
    return AgentPrimitives{
        AgentUuid:                e.agentUuid,
        AgentName:                e.agentName,
        HeartbeatIntervalSeconds: e.heartbeatIntervalSeconds,
        IsEnabled:                e.isEnabled,
        HostName:                 e.hostName,
        HostOs:                   e.hostOs,
        HostIp:                   e.hostIp,
        ClientVersion:            e.clientVersion,
        ClientPath:               e.clientPath,
        LastSeenAt:               e.lastSeenAt,
        CreatedAt:                e.createdAt,
        UpdatedAt:                e.updatedAt,
    }
}

// ToPrimitivesOrEmpty una lectura que no encuentra nada da el agente vacio.
func ToPrimitivesOrEmpty(agentEntity *AgentEntity) AgentPrimitives {
    if agentEntity == nil {
        return AgentPrimitives{}
    }
    return agentEntity.ToPrimitives()
}

func (e *AgentEntity) GetId() int {
    return e.id
}

func (e *AgentEntity) GetProjectId() int {
    return e.projectId
}

func (e *AgentEntity) GetAgentUuid() string {
    return e.agentUuid
}

func (e *AgentEntity) GetAgentName() string {
    return e.agentName
}

func (e *AgentEntity) GetApiTokenHash() string {
    return e.apiTokenHash
}

func (e *AgentEntity) GetHeartbeatIntervalSeconds() int {
    return e.heartbeatIntervalSeconds
}

func (e *AgentEntity) IsEnabled() bool {
    return e.isEnabled
}

func (e *AgentEntity) GetHostName() string {
    return e.hostName
}

func (e *AgentEntity) GetHostOs() string {
    return e.hostOs
}

func (e *AgentEntity) GetHostIp() string {
    return e.hostIp
}

func (e *AgentEntity) GetClientVersion() string {
    return e.clientVersion
}

func (e *AgentEntity) GetLastSeenAt() string {
    return e.lastSeenAt
}

func (e *AgentEntity) GetCreatedAt() string {
    return e.createdAt
}

func (e *AgentEntity) GetUpdatedAt() string {
    return e.updatedAt
}

// GetClientPath ruta del ejecutable del siem-client en su host ("" si aun no ha enviado nada o es un cliente < 0.4.0).
func (e *AgentEntity) GetClientPath() string {
    return e.clientPath
}
