package traits

import (
    sharedservices "siem-client/src/modules/shared/domain/services"
    sharedtraits "siem-client/src/modules/shared/infrastructure/traits"
    "siem-client/src/modules/shared/infrastructure/repositories/configuration"
    "siem-client/src/modules/shared/infrastructure/repositories/state"

    "siem-client/src/modules/agentconfig/domain/enums"
    "siem-client/src/modules/agentconfig/domain/entities"
    "siem-client/src/modules/agentconfig/domain/services"
    "siem-client/src/modules/agentconfig/infrastructure/repositories"
    "siem-client/src/modules/agentconfig/domain/exceptions"
)

// AgentConfigLoaderTrait lo que hacen todos los casos de uso del agente antes de nada: montar la configuracion.
//   - local: siem-client.json (carpetas, comandos, docker). Con la config remota activa es OPCIONAL: sin fichero, vacia.
//   - remota (APP_SIEM_REMOTE_CONFIG=1, defecto): los monitores del panel del backend, guardados por SyncRemoteConfig en
//     state/remote-config.json. Se suman a la local (folder / log_pattern como watchers; metricas para hostmetrics).
//
// Se embebe en el servicio (como ErrorStackTrait) para que cada pasada relea la configuracion: cambiar algo en el
// fichero o en el panel no exige reiniciar el agente.
type AgentConfigLoaderTrait struct {
    sharedtraits.ErrorStackTrait
    environmentReaderRawRepository  *configuration.EnvironmentReaderRawRepository
    stateReaderJsonRepository       *state.StateReaderJsonRepository
    agentConfigReaderJsonRepository *repositories.AgentConfigReaderJsonRepository
    agentConfigValidator            *services.AgentConfigValidator
    remoteConfigParser              *services.RemoteConfigParser
    remoteMonitorsMerger            *services.RemoteMonitorsMerger
}

func NewAgentConfigLoaderTrait() AgentConfigLoaderTrait {
    return AgentConfigLoaderTrait{
        environmentReaderRawRepository:  configuration.GetInstance(),
        stateReaderJsonRepository:       state.StateReaderJsonRepositoryGetInstance(),
        agentConfigReaderJsonRepository: repositories.AgentConfigReaderJsonRepositoryGetInstance(),
        agentConfigValidator:            services.AgentConfigValidatorGetInstance(),
        remoteConfigParser:              services.RemoteConfigParserGetInstance(),
        remoteMonitorsMerger:            services.RemoteMonitorsMergerGetInstance(),
    }
}

// GetValidAgentConfigEntityOrFail error: *AgentConfigException (404 sin fichero y sin config remota, 400 fichero o
// valores no validos) o uno inesperado (no se puede mirar si el fichero existe). Un monitor remoto que no vale no es un
// error: se ignora y queda en GetRemoteConfigWarnings.
func (t AgentConfigLoaderTrait) GetValidAgentConfigEntityOrFail() (*entities.AgentConfigEntity, error) {
    isRemoteConfigEnabled := t.environmentReaderRawRepository.IsRemoteConfigEnabled()
    agentConfigEntity, err := t.getLocalAgentConfigEntityOrNil()
    if err != nil {
        return nil, err
    }
    if agentConfigEntity == nil {
        // sin fichero: con la config remota, una config vacia (todo por defecto); sin ella, 404
        if !isRemoteConfigEnabled {
            return nil, exceptions.NotFoundCustom(
                sharedservices.Tr(enums.AgentConfigMessageEnum.CONFIG_FILE_X_NOT_FOUND, t.environmentReaderRawRepository.GetConfigPath()),
            )
        }
        agentConfigEntity = entities.AgentConfigEntityFromPrimitives(entities.AgentConfigPrimitives{})
    }

    endpointUrl := t.environmentReaderRawRepository.GetSiemEndpointUrl()
    apiToken := t.environmentReaderRawRepository.GetSiemApiToken()
    var agentConfigErrors []string
    if isRemoteConfigEnabled {
        agentConfigErrors = t.agentConfigValidator.GetErrorsWithRemoteConfig(agentConfigEntity, endpointUrl, apiToken)
    } else {
        agentConfigErrors = t.agentConfigValidator.GetErrors(agentConfigEntity, endpointUrl, apiToken)
    }
    if len(agentConfigErrors) > 0 {
        return nil, exceptions.BadRequestCustom(
            t.GetErrorStackMessage(sharedservices.Tr(enums.AgentConfigMessageEnum.CONFIG_HAS_ERRORS), agentConfigErrors),
        )
    }

    if isRemoteConfigEnabled {
        t.remoteMonitorsMerger.Merge(agentConfigEntity, t.getSavedRemoteMonitorEntities())
    }
    return agentConfigEntity, nil
}

// getLocalAgentConfigEntityOrNil siem-client.json; nil si no hay fichero (quien llama decide si eso vale).
func (t AgentConfigLoaderTrait) getLocalAgentConfigEntityOrNil() (*entities.AgentConfigEntity, error) {
    pathConfigFile := t.environmentReaderRawRepository.GetConfigPath()
    doesConfigFileExist, err := t.agentConfigReaderJsonRepository.DoesConfigFileExist(pathConfigFile)
    if err != nil {
        return nil, err
    }
    if !doesConfigFileExist {
        return nil, nil
    }

    agentConfigEntity, err := t.agentConfigReaderJsonRepository.GetAgentConfigEntity(pathConfigFile)
    if err != nil {
        return nil, exceptions.BadRequestCustom(
            sharedservices.Tr(enums.AgentConfigMessageEnum.CONFIG_FILE_X_IS_NOT_VALID_X, pathConfigFile, err.Error()),
        )
    }
    return agentConfigEntity, nil
}

// getSavedRemoteMonitorEntities la ultima config remota guardada. Sin fichero todavia (o ilegible): ninguno; el
// agente arranca igual y espera a la siguiente sincronizacion.
func (t AgentConfigLoaderTrait) getSavedRemoteMonitorEntities() []*entities.RemoteMonitorEntity {
    remoteConfig, err := t.stateReaderJsonRepository.GetState(t.environmentReaderRawRepository.GetStatePath(), enums.RemoteConfigKeyEnum.STATE_FILE)
    if err != nil {
        return []*entities.RemoteMonitorEntity{}
    }
    return t.remoteConfigParser.GetRemoteMonitorEntities(remoteConfig)
}

func (t AgentConfigLoaderTrait) GetConfigPath() string {
    return t.environmentReaderRawRepository.GetConfigPath()
}

func (t AgentConfigLoaderTrait) IsRemoteConfigEnabled() bool {
    return t.environmentReaderRawRepository.IsRemoteConfigEnabled()
}

func (t AgentConfigLoaderTrait) GetSiemEndpointUrl() string {
    return t.environmentReaderRawRepository.GetSiemEndpointUrl()
}

func (t AgentConfigLoaderTrait) GetSiemApiToken() string {
    return t.environmentReaderRawRepository.GetSiemApiToken()
}

func (t AgentConfigLoaderTrait) GetSpoolPath() string {
    return t.environmentReaderRawRepository.GetSpoolPath()
}

func (t AgentConfigLoaderTrait) GetStatePath() string {
    return t.environmentReaderRawRepository.GetStatePath()
}
