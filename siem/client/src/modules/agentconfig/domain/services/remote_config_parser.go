package services

import (
    "encoding/json"
    "errors"
    "reflect"
    "strings"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/agentconfig/domain/enums"
    "siem-client/src/modules/agentconfig/domain/entities"
)

// RemoteConfigParser lo que tiene de regla la config remota: de donde se baja y que forma tiene que traer.
type RemoteConfigParser struct{}

func RemoteConfigParserGetInstance() *RemoteConfigParser {
    return &RemoteConfigParser{}
}

// GetAgentConfigUrl la url de la config remota sale de la de ingesta (APP_SIEM_ENDPOINT_URL) cambiando el final
// /ingest-batches por /agent-config. Si la de ingesta no acaba asi, se cambia su ultimo tramo.
func (p *RemoteConfigParser) GetAgentConfigUrl(ingestEndpointUrl string) string {
    endpointUrl := strings.TrimRight(strings.TrimSpace(ingestEndpointUrl), enums.RemoteConfigPathEnum.PATH_SEPARATOR)
    if strings.HasSuffix(endpointUrl, enums.RemoteConfigPathEnum.INGEST_PATH_SUFFIX) {
        return strings.TrimSuffix(endpointUrl, enums.RemoteConfigPathEnum.INGEST_PATH_SUFFIX) + enums.RemoteConfigPathEnum.AGENT_CONFIG_PATH_SUFFIX
    }
    // el ultimo tramo de la ruta: una barra que no sea la del esquema (http://host)
    hostStartIndex := strings.Index(endpointUrl, enums.RemoteConfigPathEnum.SCHEME_SEPARATOR) + len(enums.RemoteConfigPathEnum.SCHEME_SEPARATOR)
    if lastSlash := strings.LastIndex(endpointUrl, enums.RemoteConfigPathEnum.PATH_SEPARATOR); lastSlash >= hostStartIndex {
        return endpointUrl[:lastSlash] + enums.RemoteConfigPathEnum.AGENT_CONFIG_PATH_SUFFIX
    }
    return endpointUrl + enums.RemoteConfigPathEnum.AGENT_CONFIG_PATH_SUFFIX
}

// GetRemoteConfigOrFail del body de la respuesta ({code, status, errors, data: {config_hash, monitors: [...]}}) a lo
// que se guarda en state/remote-config.json: {config_hash, monitors}. Error si no es JSON, si data no trae una lista
// de monitores o si alguno no es un objeto (una respuesta a medias no debe sustituir a la config buena guardada).
func (p *RemoteConfigParser) GetRemoteConfigOrFail(responseBody string) (map[string]any, error) {
    response := map[string]any{}
    if err := json.Unmarshal([]byte(responseBody), &response); err != nil {
        return nil, errors.New(enums.AgentConfigMessageEnum.REMOTE_RESPONSE_IS_NOT_JSON)
    }
    remoteConfigData, isObject := response[enums.RemoteConfigKeyEnum.DATA].(map[string]any)
    if !isObject {
        return nil, errors.New(enums.AgentConfigMessageEnum.REMOTE_RESPONSE_DATA_IS_MISSING)
    }
    rawMonitors, isList := remoteConfigData[enums.RemoteConfigKeyEnum.MONITORS].([]any)
    if !isList {
        return nil, errors.New(enums.AgentConfigMessageEnum.REMOTE_RESPONSE_MONITORS_NOT_ARRAY)
    }
    for _, rawMonitor := range rawMonitors {
        if _, isMonitorObject := rawMonitor.(map[string]any); !isMonitorObject {
            return nil, errors.New(enums.AgentConfigMessageEnum.REMOTE_RESPONSE_MONITORS_NOT_OBJECTS)
        }
    }
    return map[string]any{
        enums.RemoteConfigKeyEnum.CONFIG_HASH: sharedservices.GetTrimmedString(remoteConfigData, enums.RemoteConfigKeyEnum.CONFIG_HASH),
        enums.RemoteConfigKeyEnum.MONITORS:    rawMonitors,
    }, nil
}

// IsRemoteConfigChanged la config que acaba de llegar es distinta de la guardada. Con config_hash se compara el hash;
// si el backend no lo manda, el contenido (los monitores): sin hash no puede ser "cambiada" en cada pasada.
func (p *RemoteConfigParser) IsRemoteConfigChanged(remoteConfig map[string]any, savedRemoteConfig map[string]any) bool {
    savedMonitors, hasSavedMonitors := savedRemoteConfig[enums.RemoteConfigKeyEnum.MONITORS]
    if !hasSavedMonitors {
        return true
    }
    configHash := sharedservices.GetTrimmedString(remoteConfig, enums.RemoteConfigKeyEnum.CONFIG_HASH)
    if configHash != "" {
        return configHash != sharedservices.GetTrimmedString(savedRemoteConfig, enums.RemoteConfigKeyEnum.CONFIG_HASH)
    }
    return !reflect.DeepEqual(remoteConfig[enums.RemoteConfigKeyEnum.MONITORS], savedMonitors)
}

// GetRemoteMonitorEntities los monitores de una config remota guardada (state/remote-config.json ya decodificado).
func (p *RemoteConfigParser) GetRemoteMonitorEntities(remoteConfig map[string]any) []*entities.RemoteMonitorEntity {
    remoteMonitorEntities := []*entities.RemoteMonitorEntity{}
    rawMonitors, _ := remoteConfig[enums.RemoteConfigKeyEnum.MONITORS].([]any)
    for _, rawMonitor := range rawMonitors {
        if monitor, isObject := rawMonitor.(map[string]any); isObject {
            remoteMonitorEntities = append(remoteMonitorEntities, entities.RemoteMonitorEntityFromPrimitives(monitor))
        }
    }
    return remoteMonitorEntities
}
