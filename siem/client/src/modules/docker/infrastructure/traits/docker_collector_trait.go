package traits

import (
    sharedservices "siem-client/src/modules/shared/domain/services"
    "siem-client/src/modules/shared/infrastructure/repositories/state"

    agentconfigentities "siem-client/src/modules/agentconfig/domain/entities"
    agentconfigtraits "siem-client/src/modules/agentconfig/infrastructure/traits"

    collectorstraits "siem-client/src/modules/collectors/infrastructure/traits"

    "siem-client/src/modules/docker/domain/enums"
    "siem-client/src/modules/docker/domain/exceptions"
)

// DockerCollectorTrait lo comun de los cuatro colectores de Docker (estados, eventos, recursos, logs): la config
// (se relee en cada pasada), el estado entre pasadas, el spool y el error de "Docker no responde".
type DockerCollectorTrait struct {
    agentconfigtraits.AgentConfigLoaderTrait
    collectorstraits.EventsSpoolerTrait

    StateReaderJsonRepository *state.StateReaderJsonRepository
    StateWriterJsonRepository *state.StateWriterJsonRepository
}

func NewDockerCollectorTrait() DockerCollectorTrait {
    return DockerCollectorTrait{
        AgentConfigLoaderTrait:    agentconfigtraits.NewAgentConfigLoaderTrait(),
        EventsSpoolerTrait:        collectorstraits.NewEventsSpoolerTrait(),
        StateReaderJsonRepository: state.StateReaderJsonRepositoryGetInstance(),
        StateWriterJsonRepository: state.StateWriterJsonRepositoryGetInstance(),
    }
}

// GetValidConfigOrFail la config entera (el limite de eventos por lote) y su bloque docker.
func (t DockerCollectorTrait) GetValidConfigOrFail() (*agentconfigentities.AgentConfigEntity, *agentconfigentities.DockerConfigEntity, error) {
    agentConfigEntity, err := t.GetValidAgentConfigEntityOrFail()
    if err != nil {
        return nil, nil, err
    }
    return agentConfigEntity, agentConfigEntity.GetDockerConfigEntity(), nil
}

// GetDockerUnavailableException el socket no esta montado, el daemon no responde o contesta algo inesperado.
func (t DockerCollectorTrait) GetDockerUnavailableException(socketPath string, err error) error {
    return exceptions.ServiceUnavailableCustom(sharedservices.Tr(enums.DockerMessageEnum.DOCKER_UNAVAILABLE_X_X, socketPath, err.Error()))
}
