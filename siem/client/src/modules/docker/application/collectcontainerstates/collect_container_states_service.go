package collectcontainerstates

import (
    "time"

    "siem-client/src/modules/docker/domain/enums"
    "siem-client/src/modules/docker/domain/entities"
    "siem-client/src/modules/docker/domain/services"
    "siem-client/src/modules/docker/infrastructure/repositories"
    "siem-client/src/modules/docker/infrastructure/traits"
)

// CollectContainerStatesService una pasada por todos los contenedores: los que han cambiado desde la anterior (estado,
// reinicios, health, borrados) pasan al spool como eventos docker_state. Lo visto queda en
// state/docker-containers.json. En la primera pasada, un evento por contenedor con su estado de partida.
type CollectContainerStatesService struct {
    traits.DockerCollectorTrait

    containersReaderSocketRepository *repositories.ContainersReaderSocketRepository
    containerChangesDetector         *services.ContainerChangesDetector
    dockerEventBuilder               *services.DockerEventBuilder
}

func CollectContainerStatesServiceGetInstance() *CollectContainerStatesService {
    return &CollectContainerStatesService{
        DockerCollectorTrait:             traits.NewDockerCollectorTrait(),
        containersReaderSocketRepository: repositories.ContainersReaderSocketRepositoryGetInstance(),
        containerChangesDetector:         services.ContainerChangesDetectorGetInstance(),
        dockerEventBuilder:               services.DockerEventBuilderGetInstance(),
    }
}

// Invoke error: *AgentConfigException (400, 404), *DockerException (503: no responde) o uno inesperado (disco).
// Con Docker apagado en la config no hace nada (isDisabled).
func (s *CollectContainerStatesService) Invoke(collectContainerStatesDto *CollectContainerStatesDto) (*CollectContainerStatesResultDto, error) {
    agentConfigEntity, dockerConfigEntity, err := s.GetValidConfigOrFail()
    if err != nil {
        return nil, err
    }
    if !dockerConfigEntity.IsEnabled() {
        return CollectContainerStatesResultDtoFromPrimitives(map[string]any{"isDisabled": 1}), nil
    }

    containersState, err := s.StateReaderJsonRepository.GetState(s.GetStatePath(), enums.DockerStateFileEnum.CONTAINERS)
    if err != nil {
        return nil, err
    }
    containerEntities, skippedContainerIds, err := s.containersReaderSocketRepository.GetAllContainerEntities(dockerConfigEntity.GetSocketPath())
    if err != nil {
        return nil, s.GetDockerUnavailableException(dockerConfigEntity.GetSocketPath(), err)
    }

    // un contenedor que no se ha dejado inspeccionar no es una baja: se queda fuera del diff y conserva su estado
    previousContainersById := s.getPreviousContainersById(containersState)
    skippedPreviousContainersById := s.getSkippedPreviousContainersById(previousContainersById, skippedContainerIds)
    for containerId := range skippedPreviousContainersById {
        delete(previousContainersById, containerId)
    }

    isFirstScan := containersState[enums.DockerStateKeyEnum.IS_INITIALIZED] != true
    containerChangeEntities := s.containerChangesDetector.GetContainerChangeEntities(
        previousContainersById, containerEntities, isFirstScan,
    )
    now := time.Now().UTC()
    events := make([]map[string]any, 0, len(containerChangeEntities))
    for _, containerChangeEntity := range containerChangeEntities {
        events = append(events, s.dockerEventBuilder.GetContainerStateEvent(containerChangeEntity, now))
    }

    spooledBatches, err := s.SaveEventsInSpool(s.GetSpoolPath(), events, agentConfigEntity.GetMaxEventsPerBatch())
    if err != nil {
        return nil, err
    }
    if err := s.saveContainersState(containerEntities, skippedPreviousContainersById); err != nil {
        return nil, err
    }

    return CollectContainerStatesResultDtoFromPrimitives(map[string]any{
        "containers":        len(containerEntities),
        "skippedContainers": len(skippedContainerIds),
        "runningContainers": s.getRunningCount(containerEntities),
        "changes":           len(events),
        "spooledBatches":    spooledBatches,
        "results":           events,
    }), nil
}

func (s *CollectContainerStatesService) getPreviousContainersById(containersState map[string]any) map[string]map[string]any {
    previousById := map[string]map[string]any{}
    rawContainers, _ := containersState[enums.DockerStateKeyEnum.CONTAINERS].(map[string]any)
    for containerId, rawContainer := range rawContainers {
        if previousContainerState, isMap := rawContainer.(map[string]any); isMap {
            previousById[containerId] = previousContainerState
        }
    }
    return previousById
}

// getSkippedPreviousContainersById el estado anterior de los contenedores que esta pasada no ha podido inspeccionar.
func (s *CollectContainerStatesService) getSkippedPreviousContainersById(previousContainersById map[string]map[string]any, skippedContainerIds []string) map[string]map[string]any {
    skippedPreviousById := map[string]map[string]any{}
    for _, containerId := range skippedContainerIds {
        if previousContainerState, isKnown := previousContainersById[containerId]; isKnown {
            skippedPreviousById[containerId] = previousContainerState
        }
    }
    return skippedPreviousById
}

func (s *CollectContainerStatesService) saveContainersState(containerEntities []*entities.ContainerEntity, skippedPreviousContainersById map[string]map[string]any) error {
    containers := map[string]any{}
    for containerId, previousContainerState := range skippedPreviousContainersById {
        containers[containerId] = previousContainerState
    }
    for _, containerEntity := range containerEntities {
        containers[containerEntity.GetId()] = containerEntity.ToStatePrimitives()
    }
    return s.StateWriterJsonRepository.SaveState(s.GetStatePath(), enums.DockerStateFileEnum.CONTAINERS, map[string]any{
        enums.DockerStateKeyEnum.IS_INITIALIZED: true,
        enums.DockerStateKeyEnum.CONTAINERS:     containers,
    })
}

func (s *CollectContainerStatesService) getRunningCount(containerEntities []*entities.ContainerEntity) int {
    runningCount := 0
    for _, containerEntity := range containerEntities {
        if containerEntity.IsRunning() {
            runningCount++
        }
    }
    return runningCount
}
