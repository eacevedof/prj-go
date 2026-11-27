package collectinfraversions

import (
    "slices"
    "strings"
    "time"

    sharedenums "siem-client/src/modules/shared/domain/enums"
    sharedservices "siem-client/src/modules/shared/domain/services"
    "siem-client/src/modules/shared/infrastructure/components/uuid"
    "siem-client/src/modules/shared/infrastructure/repositories/spool"
    "siem-client/src/modules/shared/infrastructure/repositories/state"

    agentconfigenums "siem-client/src/modules/agentconfig/domain/enums"
    agentconfigentities "siem-client/src/modules/agentconfig/domain/entities"
    agentconfigtraits "siem-client/src/modules/agentconfig/infrastructure/traits"

    collectorsservices "siem-client/src/modules/collectors/domain/services"

    connectionsenums "siem-client/src/modules/connections/domain/enums"
    connectionsservices "siem-client/src/modules/connections/domain/services"
    connectionsrepositories "siem-client/src/modules/connections/infrastructure/repositories"

    dockerrepositories "siem-client/src/modules/docker/infrastructure/repositories"

    "siem-client/src/modules/infraversions/domain/enums"
    "siem-client/src/modules/infraversions/domain/entities"
    "siem-client/src/modules/infraversions/domain/services"
    "siem-client/src/modules/infraversions/infrastructure/repositories"
)

// CollectInfraVersionsService una pasada del monitor infra_versions que baja del panel del backend (uno por agente).
// Si le toca (interval_seconds): inventario de lo que hay en el host con su version (el sistema, los contenedores en
// marcha y los programas del host que escuchan en un puerto, cada uno marcado como expuesto o interno), diff contra el
// de la pasada anterior (state/infra-versions.json) y SOLO los cambios al spool como infra_component; cada
// FULL_REFRESH_SECONDS, el inventario entero (present). Sin monitor en la config no inventaria y borra el estado. Si en
// este sistema no se puede (no es Linux) lo avisa UNA vez con un evento is_unavailable.
//
// Docker que no responde no es un error ni una baja: sus piezas se dan por iguales que en la pasada anterior y se
// avisa (dockerWarning). Los fallos parciales (un contenedor que no se deja inspeccionar, un proceso con el cgroup
// ilegible, un `--version` que no responde) tampoco: se anotan en warnings y la pasada sigue (siem-howto 2.8); las
// piezas que no se han podido leer se dan por iguales que en la pasada anterior.
type CollectInfraVersionsService struct {
    agentconfigtraits.AgentConfigLoaderTrait

    uuidGenerator                           *uuid.UuidGenerator
    stateReaderJsonRepository               *state.StateReaderJsonRepository
    stateWriterJsonRepository               *state.StateWriterJsonRepository
    spoolWriterDiskRepository               *spool.SpoolWriterDiskRepository
    eventsBatcher                           *collectorsservices.EventsBatcher
    socketsReaderProcRepository             *connectionsrepositories.SocketsReaderProcRepository
    processesReaderProcRepository           *connectionsrepositories.ProcessesReaderProcRepository
    connectionEntitiesBuilder               *connectionsservices.ConnectionEntitiesBuilder
    containersReaderSocketRepository        *dockerrepositories.ContainersReaderSocketRepository
    executableOwnershipReaderDiskRepository *repositories.ExecutableOwnershipReaderDiskRepository
    programVersionReaderExecRepository      *repositories.ProgramVersionReaderExecRepository
    processCgroupReaderProcRepository       *repositories.ProcessCgroupReaderProcRepository
    systemReleaseReaderDiskRepository       *repositories.SystemReleaseReaderDiskRepository
    dockerComponentsBuilder                 *services.DockerComponentsBuilder
    listeningProgramsGrouper                *services.ListeningProgramsGrouper
    nativeComponentBuilder                  *services.NativeComponentBuilder
    systemComponentsBuilder                 *services.SystemComponentsBuilder
    infraComponentChangesDetector           *services.InfraComponentChangesDetector
    executableTrustChecker                  *services.ExecutableTrustChecker
    infraComponentEventBuilder              *services.InfraComponentEventBuilder
    previousInfraComponentsSelector         *services.PreviousInfraComponentsSelector
    infraFullRefreshScheduler               *services.InfraFullRefreshScheduler
    exposedComponentsCounter                *services.ExposedComponentsCounter

    collectInfraVersionsDto    *CollectInfraVersionsDto
    agentConfigEntity          *agentconfigentities.AgentConfigEntity
    infraVersionsMonitorEntity *agentconfigentities.RemoteMonitorEntity
    // state/infra-versions.json (vacio si no hay, o si es de otro monitor)
    infraVersionsState map[string]any
    now                time.Time
    // el inventario de ahora
    componentEntities   []*entities.InfraComponentEntity
    dockerWarning       string
    unreadableProcesses int
    // fallos parciales de esta pasada, y lo que no se ha podido leer (sus piezas siguen como en la anterior)
    warnings             []string
    unreadContainerNames []string
    unreadNativeExes     []string
}

func CollectInfraVersionsServiceGetInstance() *CollectInfraVersionsService {
    return &CollectInfraVersionsService{
        AgentConfigLoaderTrait:                  agentconfigtraits.NewAgentConfigLoaderTrait(),
        uuidGenerator:                           uuid.GetInstance(),
        stateReaderJsonRepository:               state.StateReaderJsonRepositoryGetInstance(),
        stateWriterJsonRepository:               state.StateWriterJsonRepositoryGetInstance(),
        spoolWriterDiskRepository:               spool.SpoolWriterDiskRepositoryGetInstance(),
        eventsBatcher:                           collectorsservices.EventsBatcherGetInstance(),
        socketsReaderProcRepository:             connectionsrepositories.SocketsReaderProcRepositoryGetInstance(),
        processesReaderProcRepository:           connectionsrepositories.ProcessesReaderProcRepositoryGetInstance(),
        connectionEntitiesBuilder:               connectionsservices.ConnectionEntitiesBuilderGetInstance(),
        containersReaderSocketRepository:        dockerrepositories.ContainersReaderSocketRepositoryGetInstance(),
        executableOwnershipReaderDiskRepository: repositories.ExecutableOwnershipReaderDiskRepositoryGetInstance(),
        programVersionReaderExecRepository:      repositories.ProgramVersionReaderExecRepositoryGetInstance(),
        processCgroupReaderProcRepository:       repositories.ProcessCgroupReaderProcRepositoryGetInstance(),
        systemReleaseReaderDiskRepository:       repositories.SystemReleaseReaderDiskRepositoryGetInstance(),
        dockerComponentsBuilder:                 services.DockerComponentsBuilderGetInstance(),
        listeningProgramsGrouper:                services.ListeningProgramsGrouperGetInstance(),
        nativeComponentBuilder:                  services.NativeComponentBuilderGetInstance(),
        systemComponentsBuilder:                 services.SystemComponentsBuilderGetInstance(),
        infraComponentChangesDetector:           services.InfraComponentChangesDetectorGetInstance(),
        executableTrustChecker:                  services.ExecutableTrustCheckerGetInstance(),
        infraComponentEventBuilder:              services.InfraComponentEventBuilderGetInstance(),
        previousInfraComponentsSelector:         services.PreviousInfraComponentsSelectorGetInstance(),
        infraFullRefreshScheduler:               services.InfraFullRefreshSchedulerGetInstance(),
        exposedComponentsCounter:                services.ExposedComponentsCounterGetInstance(),
    }
}

// Invoke error: *AgentConfigException (400, 404) o uno inesperado (disco). No poder inventariar en este sistema no es
// un error del servicio: es un evento is_unavailable (una vez).
func (s *CollectInfraVersionsService) Invoke(collectInfraVersionsDto *CollectInfraVersionsDto) (*CollectInfraVersionsResultDto, error) {
    s.collectInfraVersionsDto = collectInfraVersionsDto
    agentConfigEntity, err := s.GetValidAgentConfigEntityOrFail()
    if err != nil {
        return nil, err
    }
    s.agentConfigEntity = agentConfigEntity
    s.infraVersionsMonitorEntity = agentConfigEntity.GetInfraVersionsMonitorEntityOrNil()
    if s.infraVersionsMonitorEntity == nil {
        // el monitor se ha borrado (o nunca hubo): deja de inventariar y olvida el inventario
        if err := s.stateWriterJsonRepository.DeleteState(s.GetStatePath(), enums.InfraVersionsStateEnum.STATE_FILE); err != nil {
            return nil, err
        }
        return CollectInfraVersionsResultDtoFromPrimitives(map[string]any{"isDisabled": true}), nil
    }

    if err := s.loadInfraVersionsState(); err != nil {
        return nil, err
    }
    s.now = time.Now().UTC()
    if !s.isDue() {
        return CollectInfraVersionsResultDtoFromPrimitives(map[string]any{}), nil
    }
    if !s.socketsReaderProcRepository.IsSupported() {
        return s.finishUnavailablePass(sharedservices.Tr(enums.InfraVersionsMessageEnum.OS_X_IS_NOT_SUPPORTED, s.socketsReaderProcRepository.GetOsName()))
    }

    // nil = no hay inventario anterior: lo que haya sale como estado de partida
    previousComponents, _ := s.infraVersionsState[enums.InfraVersionsStateEnum.COMPONENTS].(map[string]any)
    if err := s.loadSystemAndDockerComponents(previousComponents); err != nil {
        return nil, err
    }
    if s.infraVersionsMonitorEntity.GetConfigBoolOrTrue(agentconfigenums.RemoteConfigKeyEnum.IS_NATIVE_INCLUDED) {
        if err := s.tryToLoadNativeComponents(); err != nil {
            return s.finishUnavailablePass(sharedservices.Tr(enums.InfraVersionsMessageEnum.CANNOT_READ_SOCKETS_X, err.Error()))
        }
    }
    s.componentEntities = append(s.componentEntities, s.previousInfraComponentsSelector.GetUnreadEntities(
        previousComponents, s.componentEntities, s.unreadContainerNames, s.unreadNativeExes,
    )...)

    isFullRefresh, lastFullUnix := s.infraFullRefreshScheduler.GetFullRefreshAndLastFullUnix(
        previousComponents != nil, int64(sharedservices.GetInt(s.infraVersionsState, enums.InfraVersionsStateEnum.LAST_FULL_UNIX)), s.now.Unix(),
    )
    var changeEntities []*entities.InfraComponentChangeEntity
    var nextComponents map[string]any
    if isFullRefresh {
        changeEntities, nextComponents = s.infraComponentChangesDetector.GetFullRefreshChangesAndNextComponents(previousComponents, s.componentEntities)
    } else {
        changeEntities, nextComponents = s.infraComponentChangesDetector.GetChangesAndNextComponents(previousComponents, s.componentEntities)
    }

    events := []map[string]any{}
    countByAction := map[string]int{}
    for _, changeEntity := range changeEntities {
        events = append(events, s.infraComponentEventBuilder.GetChangeEvent(s.infraVersionsMonitorEntity, changeEntity, s.now))
        countByAction[changeEntity.GetAction()]++
    }
    spooledBatches, err := s.saveSpoolBatches(events)
    if err != nil {
        return nil, err
    }
    err = s.stateWriterJsonRepository.SaveState(s.GetStatePath(), enums.InfraVersionsStateEnum.STATE_FILE, map[string]any{
        enums.InfraVersionsStateEnum.MONITOR_UUID:   s.infraVersionsMonitorEntity.GetMonitorUuid(),
        enums.InfraVersionsStateEnum.LAST_RUN_UNIX:  s.now.Unix(),
        enums.InfraVersionsStateEnum.LAST_FULL_UNIX: lastFullUnix,
        enums.InfraVersionsStateEnum.IS_UNAVAILABLE: false,
        enums.InfraVersionsStateEnum.COMPONENTS:     nextComponents,
    })
    if err != nil {
        return nil, err
    }

    return CollectInfraVersionsResultDtoFromPrimitives(map[string]any{
        "isSampled":              true,
        "componentsCount":        len(nextComponents),
        "exposedComponentsCount": s.exposedComponentsCounter.GetExposedComponentsCount(nextComponents),
        "detected":               countByAction[enums.InfraComponentActionEnum.DETECTED],
        "changed":                countByAction[enums.InfraComponentActionEnum.CHANGED],
        "removed":                countByAction[enums.InfraComponentActionEnum.REMOVED],
        "present":                countByAction[enums.InfraComponentActionEnum.PRESENT],
        "dockerWarning":          s.dockerWarning,
        "unreadableProcesses":    s.unreadableProcesses,
        "warnings":               s.warnings,
        "spooledBatches":         spooledBatches,
        "results":                events,
    }), nil
}

// loadInfraVersionsState el inventario de otro monitor (se borro y se creo otro) no vale: se empieza de cero.
func (s *CollectInfraVersionsService) loadInfraVersionsState() error {
    infraVersionsState, err := s.stateReaderJsonRepository.GetState(s.GetStatePath(), enums.InfraVersionsStateEnum.STATE_FILE)
    if err != nil {
        return err
    }
    if sharedservices.GetTrimmedString(infraVersionsState, enums.InfraVersionsStateEnum.MONITOR_UUID) != s.infraVersionsMonitorEntity.GetMonitorUuid() {
        infraVersionsState = map[string]any{}
    }
    s.infraVersionsState = infraVersionsState
    return nil
}

// isDue le toca por interval_seconds, es la primera pasada o se ha forzado (infra-versions-collect --force=1).
func (s *CollectInfraVersionsService) isDue() bool {
    lastRunUnix := int64(sharedservices.GetInt(s.infraVersionsState, enums.InfraVersionsStateEnum.LAST_RUN_UNIX))
    return s.collectInfraVersionsDto.IsForced() || lastRunUnix == 0 ||
        s.now.Unix()-lastRunUnix >= int64(s.infraVersionsMonitorEntity.GetIntervalSeconds())
}

// loadSystemAndDockerComponents la distribucion y el kernel siempre; con is_docker_included, el motor y los
// contenedores en marcha. Docker sin respuesta: las piezas de Docker de la pasada anterior siguen tal cual. Error si
// os-release o el kernel existen pero no se pueden leer (sin ellos, el diff daria sus piezas por bajas).
func (s *CollectInfraVersionsService) loadSystemAndDockerComponents(previousComponents map[string]any) error {
    osReleaseText, err := s.systemReleaseReaderDiskRepository.GetFileText(enums.InfraPathEnum.OS_RELEASE_PATH)
    if err != nil {
        return err
    }
    kernelRelease, err := s.systemReleaseReaderDiskRepository.GetFileText(enums.InfraPathEnum.KERNEL_RELEASE)
    if err != nil {
        return err
    }
    s.componentEntities = []*entities.InfraComponentEntity{}
    s.dockerWarning = ""
    s.warnings = []string{}
    s.unreadContainerNames = []string{}
    s.unreadNativeExes = []string{}
    if !s.infraVersionsMonitorEntity.GetConfigBoolOrTrue(agentconfigenums.RemoteConfigKeyEnum.IS_DOCKER_INCLUDED) {
        s.componentEntities = append(s.componentEntities, s.systemComponentsBuilder.GetComponentEntities(osReleaseText, kernelRelease, "")...)
        return nil
    }

    socketPath := s.agentConfigEntity.GetDockerConfigEntity().GetSocketPath()
    engineVersion, err := s.containersReaderSocketRepository.GetEngineVersion(socketPath)
    var inspects []map[string]any
    var unreadContainerNames []string
    if err == nil {
        inspects, unreadContainerNames, err = s.containersReaderSocketRepository.GetRunningContainerInspects(socketPath)
    }
    if err != nil {
        // sin socket no hay Docker en esta maquina: no es un aviso, simplemente no hay piezas de Docker
        if s.containersReaderSocketRepository.IsSocketPresent(socketPath) {
            s.dockerWarning = sharedservices.Tr(enums.InfraVersionsMessageEnum.DOCKER_UNAVAILABLE_X, err.Error())
            s.componentEntities = append(s.componentEntities, s.previousInfraComponentsSelector.GetDockerManagedEntities(previousComponents)...)
        }
        s.componentEntities = append(s.componentEntities, s.systemComponentsBuilder.GetComponentEntities(osReleaseText, kernelRelease, "")...)
        return nil
    }

    s.componentEntities = append(s.componentEntities, s.systemComponentsBuilder.GetComponentEntities(osReleaseText, kernelRelease, engineVersion)...)
    for _, inspect := range inspects {
        s.componentEntities = append(s.componentEntities, s.dockerComponentsBuilder.GetComponentEntities(inspect)...)
    }
    if len(unreadContainerNames) > 0 {
        s.unreadContainerNames = unreadContainerNames
        s.warnings = append(s.warnings, sharedservices.Tr(enums.InfraVersionsMessageEnum.X_CONTAINERS_NOT_INSPECTED_X,
            len(unreadContainerNames), strings.Join(unreadContainerNames, enums.InfraVersionsMessageEnum.WARNINGS_LIST_SEPARATOR)))
    }
    return nil
}

// tryToLoadNativeComponents los programas del host que escuchan (fuera de contenedores y sin el propio agente), con la
// version que dicen ellos mismos si son conocidos. Un error = no se pueden leer los sockets. Un proceso cuyo cgroup no
// se puede leer NO cuenta como del host (podria ser de un contenedor): fuera, con aviso, y su pieza sigue como estaba.
func (s *CollectInfraVersionsService) tryToLoadNativeComponents() error {
    socketEntities, err := s.socketsReaderProcRepository.GetAllSocketEntities(connectionsenums.ProcPathEnum.PROC_PATH)
    if err != nil {
        return err
    }
    processEntityByInode, unreadableProcesses, err := s.processesReaderProcRepository.GetProcessEntitiesByInode(connectionsenums.ProcPathEnum.PROC_PATH)
    if err != nil {
        return err
    }
    s.unreadableProcesses = unreadableProcesses

    connectionEntities := s.connectionEntitiesBuilder.GetConnectionEntities(socketEntities, processEntityByInode, map[int]string{})
    pids := []int{}
    exeByPid := map[int]string{}
    for _, processEntity := range processEntityByInode {
        if _, isSeen := exeByPid[processEntity.GetPid()]; isSeen {
            continue
        }
        pids = append(pids, processEntity.GetPid())
        exeByPid[processEntity.GetPid()] = processEntity.GetExe()
    }
    slices.Sort(pids)
    excludedPids, unreadableCgroupPids := s.processCgroupReaderProcRepository.GetNotHostPids(connectionsenums.ProcPathEnum.PROC_PATH, pids)
    excludedPids[s.collectInfraVersionsDto.GetAgentPid()] = true
    s.addUnreadableCgroupWarning(unreadableCgroupPids, exeByPid)

    for _, listeningProgramEntity := range s.listeningProgramsGrouper.GetListeningProgramEntities(connectionEntities, excludedPids) {
        nativeProgramRuleEntity := s.nativeComponentBuilder.GetRuleOrNil(listeningProgramEntity.GetProgramName())
        commandOutput := ""
        if nativeProgramRuleEntity != nil && listeningProgramEntity.GetExe() != "" {
            commandOutput = s.getTrustedVersionOutput(listeningProgramEntity.GetExe(), nativeProgramRuleEntity.GetArgs())
        }
        s.componentEntities = append(s.componentEntities, s.nativeComponentBuilder.GetComponentEntity(listeningProgramEntity, nativeProgramRuleEntity, commandOutput))
    }
    return nil
}

// addUnreadableCgroupWarning los procesos que escuchan con el cgroup ilegible: un aviso y sus ejecutables, para que
// sus piezas sigan como en la pasada anterior (no son bajas).
func (s *CollectInfraVersionsService) addUnreadableCgroupWarning(unreadableCgroupPids []int, exeByPid map[int]string) {
    if len(unreadableCgroupPids) == 0 {
        return
    }
    pidTexts := []string{}
    for _, pid := range unreadableCgroupPids {
        pidTexts = append(pidTexts, sharedservices.ToString(pid))
        if exe := exeByPid[pid]; exe != "" && !slices.Contains(s.unreadNativeExes, exe) {
            s.unreadNativeExes = append(s.unreadNativeExes, exe)
        }
    }
    s.warnings = append(s.warnings, sharedservices.Tr(enums.InfraVersionsMessageEnum.X_PROCESSES_UNREADABLE_CGROUP_X,
        len(unreadableCgroupPids), strings.Join(pidTexts, enums.InfraVersionsMessageEnum.WARNINGS_LIST_SEPARATOR)))
}

// getTrustedVersionOutput la salida de `<exe> <args>` solo si el ejecutable (sin enlaces) y sus directorios hasta / son
// de root y nadie mas puede escribirlos (ExecutableTrustChecker): el agente corre como root y no debe lanzar el binario
// de un usuario. Si no es de fiar, vacio: la pieza sale sin version (el detector conserva la conocida). Si no se
// puede comprobar o el `--version` falla, ademas un aviso.
func (s *CollectInfraVersionsService) getTrustedVersionOutput(exe string, args []string) string {
    resolvedExe, fileOwnershipEntities, err := s.executableOwnershipReaderDiskRepository.GetResolvedExeAndOwnershipEntities(exe)
    if err != nil {
        s.warnings = append(s.warnings, sharedservices.Tr(enums.InfraVersionsMessageEnum.CANNOT_CHECK_OWNER_OF_X_X, exe, err.Error()))
        return ""
    }
    if !s.executableTrustChecker.IsTrusted(fileOwnershipEntities) {
        return ""
    }
    versionOutput, err := s.programVersionReaderExecRepository.GetVersionOutput(resolvedExe, args)
    if err != nil {
        s.warnings = append(s.warnings, sharedservices.Tr(enums.InfraVersionsMessageEnum.CANNOT_GET_VERSION_OF_X_X, resolvedExe, err.Error()))
        return ""
    }
    return versionOutput
}

// finishUnavailablePass la pasada que no ha podido inventariar (sistema no soportado o sockets ilegibles): el aviso
// (una vez) al spool, el estado y el resultado.
func (s *CollectInfraVersionsService) finishUnavailablePass(unavailableReason string) (*CollectInfraVersionsResultDto, error) {
    unavailableEvents := s.getUnavailableEvents(unavailableReason)
    spooledBatches, err := s.saveUnavailableState(unavailableEvents)
    if err != nil {
        return nil, err
    }
    return s.getUnavailableResult(unavailableEvents, spooledBatches), nil
}

// getUnavailableEvents el aviso va una sola vez por monitor: el estado recuerda que ya se mando.
func (s *CollectInfraVersionsService) getUnavailableEvents(unavailableReason string) []map[string]any {
    if s.isAlreadyWarnedAsUnavailable() {
        return []map[string]any{}
    }
    return []map[string]any{s.infraComponentEventBuilder.GetUnavailableEvent(s.infraVersionsMonitorEntity, unavailableReason, s.now)}
}

// saveUnavailableState el aviso al spool y el estado marcado is_unavailable. El inventario anterior (y cuando fue el
// ultimo reenvio entero) se CONSERVA: un fallo puntual leyendo sockets no lo vacia, y cuando se vuelve a poder el diff
// sigue contra el (sin una tanda de detected con is_initial ni bajas falsas). Devuelve cuantos lotes.
func (s *CollectInfraVersionsService) saveUnavailableState(unavailableEvents []map[string]any) (int, error) {
    spooledBatches, err := s.saveSpoolBatches(unavailableEvents)
    if err != nil {
        return 0, err
    }
    unavailableState := map[string]any{
        enums.InfraVersionsStateEnum.MONITOR_UUID:   s.infraVersionsMonitorEntity.GetMonitorUuid(),
        enums.InfraVersionsStateEnum.LAST_RUN_UNIX:  s.now.Unix(),
        enums.InfraVersionsStateEnum.IS_UNAVAILABLE: true,
    }
    if previousComponents, hasComponents := s.infraVersionsState[enums.InfraVersionsStateEnum.COMPONENTS].(map[string]any); hasComponents {
        unavailableState[enums.InfraVersionsStateEnum.COMPONENTS] = previousComponents
        unavailableState[enums.InfraVersionsStateEnum.LAST_FULL_UNIX] = sharedservices.GetInt(s.infraVersionsState, enums.InfraVersionsStateEnum.LAST_FULL_UNIX)
    }
    if err := s.stateWriterJsonRepository.SaveState(s.GetStatePath(), enums.InfraVersionsStateEnum.STATE_FILE, unavailableState); err != nil {
        return 0, err
    }
    return spooledBatches, nil
}

// getUnavailableResult isUnavailable solo en la pasada que manda el aviso.
func (s *CollectInfraVersionsService) getUnavailableResult(unavailableEvents []map[string]any, spooledBatches int) *CollectInfraVersionsResultDto {
    return CollectInfraVersionsResultDtoFromPrimitives(map[string]any{
        "isUnavailable":  len(unavailableEvents) > 0,
        "spooledBatches": spooledBatches,
        "results":        unavailableEvents,
    })
}

func (s *CollectInfraVersionsService) isAlreadyWarnedAsUnavailable() bool {
    return s.infraVersionsState[enums.InfraVersionsStateEnum.IS_UNAVAILABLE] == true
}

// saveSpoolBatches los eventos al spool en lotes de max_events_per_batch; devuelve cuantos lotes.
func (s *CollectInfraVersionsService) saveSpoolBatches(events []map[string]any) (int, error) {
    spooledBatches := 0
    for _, batchEvents := range s.eventsBatcher.GetBatches(events, s.agentConfigEntity.GetMaxEventsPerBatch()) {
        if err := s.spoolWriterDiskRepository.SaveSpoolBatch(s.GetSpoolPath(), s.uuidGenerator.GetUniqueIdWithPrefix(sharedenums.SpoolEnum.BATCH_ID_PREFIX), batchEvents); err != nil {
            return 0, err
        }
        spooledBatches++
    }
    return spooledBatches, nil
}
