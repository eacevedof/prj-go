package commands

import (
    "context"
    "errors"
    "fmt"
    "os"
    "os/signal"
    "strings"
    "syscall"
    "time"

    sharedenums "siem-client/src/modules/shared/domain/enums"
    sharedservices "siem-client/src/modules/shared/domain/services"
    "siem-client/src/modules/shared/infrastructure/repositories/configuration"
    sharedcommands "siem-client/src/modules/shared/infrastructure/commands"
    sharedexceptions "siem-client/src/modules/shared/infrastructure/exceptions"

    "siem-client/src/modules/agentconfig/application/checkagentconfig"
    "siem-client/src/modules/agentconfig/application/syncremoteconfig"
    agentconfigexceptions "siem-client/src/modules/agentconfig/domain/exceptions"

    "siem-client/src/modules/collectors/application/collectfilelines"
    "siem-client/src/modules/collectors/application/runduecommands"

    "siem-client/src/modules/hostmetrics/application/collecthostmetrics"

    "siem-client/src/modules/connections/application/collectconnectionchanges"

    "siem-client/src/modules/docker/application/collectcontainerlogs"
    "siem-client/src/modules/docker/application/collectcontainerstates"
    "siem-client/src/modules/docker/application/collectcontainerstats"
    "siem-client/src/modules/docker/application/collectdaemonevents"
    dockerexceptions "siem-client/src/modules/docker/domain/exceptions"

    "siem-client/src/modules/infraversions/application/collectinfraversions"

    "siem-client/src/modules/shipper/application/sendspooledevents"
    shipperexceptions "siem-client/src/modules/shipper/domain/exceptions"

    "siem-client/src/modules/agent/domain/enums"
)

const (
    // cada cuanto se pide al backend la config remota (los monitores del panel)
    remoteConfigSyncInterval = 60 * time.Second
    stepRemoteMonitors       = "config-monitors"
)

// RunAgentCommand ./console agent-run   el agente: un bucle que hasta Ctrl+C (o SIGTERM del servicio) hace
//   - al arrancar y cada 60 s: baja del backend su config remota (los monitores que se crean en el panel).
//   - cada collect_interval_seconds: lineas nuevas de las carpetas vigiladas + comandos a los que les toca + metricas
//     del host a las que les toca (cpu, memoria, disco, gpu, red) + conexiones de red que abren o cierran (si el
//     panel tiene un monitor connections para este agente; solo Linux) + inventario de versiones de infra (si el panel
//     tiene un monitor infra_versions; solo Linux) + Docker
//     (estados, eventos del daemon, recursos si tocan, logs) -> spool.
//   - cada send_interval_seconds: spool -> backend (o el latido si no hay nada).
//
// Es el controller de todos los casos de uso: el unico que captura. Un fallo se imprime y se loguea, y el bucle sigue
// (el backend caido no para la recogida: el spool aguanta). Un mismo error no se repite en pantalla en cada vuelta.
// Si la configuracion no vale al arrancar, no arranca (exit 1).
type RunAgentCommand struct {
    sharedcommands.AbstractConsoleCommand
    lastErrorByStep map[string]string
}

func RunAgentCommandGetInstance(input []string) *RunAgentCommand {
    return &RunAgentCommand{
        AbstractConsoleCommand: sharedcommands.NewAbstractConsoleCommand(input),
        lastErrorByStep:        map[string]string{},
    }
}

func (c *RunAgentCommand) Run() {
    // antes de validar: asi el primer arranque ya cuenta con los monitores del panel (si el backend responde)
    c.syncRemoteConfig()
    checkAgentConfigResultDto, err := checkagentconfig.CheckAgentConfigServiceGetInstance().Invoke(
        checkagentconfig.CheckAgentConfigDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        var agentConfigException *agentconfigexceptions.AgentConfigException
        if errors.As(err, &agentConfigException) {
            c.ExitWithDomainError(agentConfigException)
        }
        c.ExitWithUnexpectedError(err, "RunAgentCommand.Run")
    }

    environment := configuration.GetInstance()
    c.printLine(c.GetBlue(sharedservices.Tr(
        enums.AgentMessageEnum.STARTED_X_X_X_X_X_X_X_X_X_X_X_X,
        environment.GetAppName(), environment.GetAppVersion(), checkAgentConfigResultDto.GetEndpointUrl(),
        checkAgentConfigResultDto.GetWatchersCount(), checkAgentConfigResultDto.GetCommandsCount(),
        checkAgentConfigResultDto.GetMetricMonitorsCount(), c.getOnOff(checkAgentConfigResultDto.IsConnectionsEnabled()),
        c.getOnOff(checkAgentConfigResultDto.IsInfraVersionsEnabled()),
        c.getOnOff(checkAgentConfigResultDto.IsDockerEnabled()),
        c.getOnOff(checkAgentConfigResultDto.IsRemoteConfigEnabled()),
        checkAgentConfigResultDto.GetCollectIntervalSeconds(), checkAgentConfigResultDto.GetSendIntervalSeconds(),
    )))
    c.printStepWarningIfChanged(stepRemoteMonitors, strings.Join(checkAgentConfigResultDto.GetRemoteConfigWarnings(), enums.AgentMessageEnum.PARTS_SEPARATOR))

    stopContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    collectInterval := time.Duration(checkAgentConfigResultDto.GetCollectIntervalSeconds()) * time.Second
    sendInterval := time.Duration(checkAgentConfigResultDto.GetSendIntervalSeconds()) * time.Second
    var nextCollectAt, nextSendAt time.Time
    nextSyncAt := time.Now().Add(remoteConfigSyncInterval)
    ticker := time.NewTicker(time.Second)
    defer ticker.Stop()
    for {
        now := time.Now()
        if !now.Before(nextSyncAt) {
            c.syncRemoteConfig()
            c.printRemoteMonitorsWarnings()
            nextSyncAt = now.Add(remoteConfigSyncInterval)
        }
        if !now.Before(nextCollectAt) {
            c.collectFileLines()
            c.runDueCommands()
            c.collectHostMetrics()
            c.collectConnectionChanges()
            c.collectInfraVersions()
            c.collectDocker()
            nextCollectAt = now.Add(collectInterval)
        }
        if !now.Before(nextSendAt) {
            c.sendSpooledEvents()
            nextSendAt = now.Add(sendInterval)
        }

        select {
        case <-stopContext.Done():
            c.printLine(enums.AgentMessageEnum.STOP_SIGNAL_RECEIVED)
            return
        case <-ticker.C:
        }
    }
}

// syncRemoteConfig baja del backend los monitores del panel (al arrancar y cada remoteConfigSyncInterval). Si falla,
// el agente sigue con la ultima config guardada y se avisa una vez.
func (c *RunAgentCommand) syncRemoteConfig() {
    const step = "config-sync"
    syncRemoteConfigResultDto, err := syncremoteconfig.SyncRemoteConfigServiceGetInstance().Invoke(
        syncremoteconfig.SyncRemoteConfigDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        c.printStepError(step, err)
        return
    }
    if syncRemoteConfigResultDto.IsDisabled() {
        return
    }
    if c.lastErrorByStep[step] != "" {
        c.printLine(c.GetGreen(sharedservices.Tr(enums.AgentMessageEnum.X_REMOTE_CONFIG_REACHABLE_AGAIN, step)))
    }
    c.lastErrorByStep[step] = ""
    if syncRemoteConfigResultDto.IsChanged() {
        c.printLine(sharedservices.Tr(enums.AgentMessageEnum.X_REMOTE_CONFIG_UPDATED_X, step, syncRemoteConfigResultDto.GetMonitors()))
    }
}

// printRemoteMonitorsWarnings monitores del panel que no se han podido aplicar (regex o path no validos, nombre que
// choca con un watcher local): se avisa cuando cambia la lista, no en cada pasada. Si la config ha dejado de valer
// (siem-client.json editado con el agente en marcha), se avisa como el error de cualquier otro paso.
func (c *RunAgentCommand) printRemoteMonitorsWarnings() {
    checkAgentConfigResultDto, err := checkagentconfig.CheckAgentConfigServiceGetInstance().Invoke(
        checkagentconfig.CheckAgentConfigDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        c.printStepError(stepRemoteMonitors, err)
        return
    }
    c.printStepWarningIfChanged(stepRemoteMonitors, strings.Join(checkAgentConfigResultDto.GetRemoteConfigWarnings(), enums.AgentMessageEnum.PARTS_SEPARATOR))
}

func (c *RunAgentCommand) collectHostMetrics() {
    const step = "metrics-collect"
    collectHostMetricsResultDto, err := collecthostmetrics.CollectHostMetricsServiceGetInstance().Invoke(
        collecthostmetrics.CollectHostMetricsDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        c.printStepError(step, err)
        return
    }
    c.lastErrorByStep[step] = ""
    if collectHostMetricsResultDto.GetSampledMonitors() > 0 || collectHostMetricsResultDto.GetUnavailableMonitors() > 0 {
        c.printLine(sharedservices.Tr(enums.AgentMessageEnum.X_X_SAMPLED_X_NOT_AVAILABLE, step,
            collectHostMetricsResultDto.GetSampledMonitors(), collectHostMetricsResultDto.GetUnavailableMonitors()))
    }
}

// collectConnectionChanges el monitor connections del panel: sin el no hace nada (y olvida la foto). Los procesos que
// no se han podido leer (sin root) se avisan cuando cambia su numero, no en cada pasada.
func (c *RunAgentCommand) collectConnectionChanges() {
    const step = "connections-collect"
    const stepUnreadable = "connections-processes"
    collectConnectionChangesResultDto, err := collectconnectionchanges.CollectConnectionChangesServiceGetInstance().Invoke(
        collectconnectionchanges.CollectConnectionChangesDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        c.printStepError(step, err)
        return
    }
    c.lastErrorByStep[step] = ""
    if collectConnectionChangesResultDto.IsUnavailable() {
        c.printLine(c.GetYellow(sharedservices.Tr(enums.AgentMessageEnum.X_NOT_AVAILABLE_ON_THIS_SYSTEM, step)))
    }
    if !collectConnectionChangesResultDto.IsSampled() {
        return
    }
    unreadableWarning := ""
    if unreadableProcesses := collectConnectionChangesResultDto.GetUnreadableProcesses(); unreadableProcesses > 0 {
        unreadableWarning = sharedservices.Tr(enums.AgentMessageEnum.X_UNREADABLE_PROCESSES_SOCKETS, unreadableProcesses)
    }
    c.printStepWarningIfChanged(stepUnreadable, unreadableWarning)
    if collectConnectionChangesResultDto.GetOpened() > 0 || collectConnectionChangesResultDto.GetClosed() > 0 {
        c.printLine(sharedservices.Tr(enums.AgentMessageEnum.X_X_OPENED_X_CLOSED_X_WATCHED, step,
            collectConnectionChangesResultDto.GetOpened(), collectConnectionChangesResultDto.GetClosed(),
            collectConnectionChangesResultDto.GetConnections()))
    }
}

// collectInfraVersions el monitor infra_versions del panel: sin el no hace nada (y olvida el inventario). Docker sin
// respuesta, los procesos que no se han podido leer y los fallos parciales de la pasada (warnings) se avisan cuando
// cambian, no en cada pasada.
func (c *RunAgentCommand) collectInfraVersions() {
    const step = "infra-versions-collect"
    const stepDocker = "infra-versions-docker"
    const stepUnreadable = "infra-versions-processes"
    const stepWarnings = "infra-versions-warnings"
    collectInfraVersionsResultDto, err := collectinfraversions.CollectInfraVersionsServiceGetInstance().Invoke(
        collectinfraversions.CollectInfraVersionsDtoFromPrimitives(map[string]any{"agentPid": os.Getpid()}),
    )
    if err != nil {
        c.printStepError(step, err)
        return
    }
    c.lastErrorByStep[step] = ""
    if collectInfraVersionsResultDto.IsUnavailable() {
        c.printLine(c.GetYellow(sharedservices.Tr(enums.AgentMessageEnum.X_NOT_AVAILABLE_ON_THIS_SYSTEM, step)))
    }
    if !collectInfraVersionsResultDto.IsSampled() {
        return
    }
    c.printStepWarningIfChanged(stepDocker, collectInfraVersionsResultDto.GetDockerWarning())
    unreadableWarning := ""
    if unreadableProcesses := collectInfraVersionsResultDto.GetUnreadableProcesses(); unreadableProcesses > 0 {
        unreadableWarning = sharedservices.Tr(enums.AgentMessageEnum.X_UNREADABLE_PROCESSES_LISTENING_PROGRAMS, unreadableProcesses)
    }
    c.printStepWarningIfChanged(stepUnreadable, unreadableWarning)
    c.printStepWarningIfChanged(stepWarnings, strings.Join(collectInfraVersionsResultDto.GetWarnings(), enums.AgentMessageEnum.PARTS_SEPARATOR))
    if collectInfraVersionsResultDto.GetDetected()+collectInfraVersionsResultDto.GetChanged()+collectInfraVersionsResultDto.GetRemoved() > 0 {
        c.printLine(sharedservices.Tr(enums.AgentMessageEnum.X_X_DETECTED_X_CHANGED_X_REMOVED_X_X, step,
            collectInfraVersionsResultDto.GetDetected(), collectInfraVersionsResultDto.GetChanged(),
            collectInfraVersionsResultDto.GetRemoved(), collectInfraVersionsResultDto.GetComponentsCount(),
            collectInfraVersionsResultDto.GetExposedComponentsCount()))
    }
}

func (c *RunAgentCommand) collectFileLines() {
    const step = "files-collect"
    collectFileLinesResultDto, err := collectfilelines.CollectFileLinesServiceGetInstance().Invoke(
        collectfilelines.CollectFileLinesDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        c.printStepError(step, err)
        return
    }

    problems := []string{}
    if missingFolders := collectFileLinesResultDto.GetMissingFolders(); len(missingFolders) > 0 {
        problems = append(problems, sharedservices.Tr(enums.AgentMessageEnum.MISSING_FOLDERS_X, strings.Join(missingFolders, enums.AgentMessageEnum.LIST_SEPARATOR)))
    }
    if unreadableFiles := collectFileLinesResultDto.GetUnreadableFiles(); len(unreadableFiles) > 0 {
        problems = append(problems, sharedservices.Tr(enums.AgentMessageEnum.UNREADABLE_FILES_X, strings.Join(unreadableFiles, enums.AgentMessageEnum.LIST_SEPARATOR)))
    }
    c.printStepWarningIfChanged(step, strings.Join(problems, enums.AgentMessageEnum.PARTS_SEPARATOR))
    if collectFileLinesResultDto.GetLinesCollected() > 0 {
        c.printLine(sharedservices.Tr(enums.AgentMessageEnum.X_X_LINES_FROM_X_FILES, step,
            collectFileLinesResultDto.GetLinesCollected(), collectFileLinesResultDto.GetFilesRead()))
    }
}

func (c *RunAgentCommand) runDueCommands() {
    const step = "commands-run"
    runDueCommandsResultDto, err := runduecommands.RunDueCommandsServiceGetInstance().Invoke(
        runduecommands.RunDueCommandsDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        c.printStepError(step, err)
        return
    }
    c.lastErrorByStep[step] = ""
    if runDueCommandsResultDto.GetRanCommands() > 0 {
        c.printLine(sharedservices.Tr(enums.AgentMessageEnum.X_X_RAN_X_FAILED, step,
            runDueCommandsResultDto.GetRanCommands(), runDueCommandsResultDto.GetFailedCommands()))
    }
}

// collectDocker los cuatro colectores de Docker; con el bloque docker apagado no hacen nada. Si Docker no responde se
// avisa una vez (como el backend caido) y el resto del agente sigue.
func (c *RunAgentCommand) collectDocker() {
    const step = "docker-collect"
    collectContainerStatesResultDto, err := collectcontainerstates.CollectContainerStatesServiceGetInstance().Invoke(
        collectcontainerstates.CollectContainerStatesDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        c.printStepError(step, err)
        return
    }
    if collectContainerStatesResultDto.IsDisabled() {
        return
    }
    collectDaemonEventsResultDto, err := collectdaemonevents.CollectDaemonEventsServiceGetInstance().Invoke(
        collectdaemonevents.CollectDaemonEventsDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        c.printStepError(step, err)
        return
    }
    collectContainerStatsResultDto, err := collectcontainerstats.CollectContainerStatsServiceGetInstance().Invoke(
        collectcontainerstats.CollectContainerStatsDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        c.printStepError(step, err)
        return
    }
    collectContainerLogsResultDto, err := collectcontainerlogs.CollectContainerLogsServiceGetInstance().Invoke(
        collectcontainerlogs.CollectContainerLogsDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        c.printStepError(step, err)
        return
    }

    if c.lastErrorByStep[step] != "" {
        c.printLine(c.GetGreen(sharedservices.Tr(enums.AgentMessageEnum.X_DOCKER_REACHABLE_AGAIN, step)))
    }
    c.lastErrorByStep[step] = ""
    changes := collectContainerStatesResultDto.GetChanges()
    daemonEvents := collectDaemonEventsResultDto.GetDaemonEvents()
    sampledContainers := collectContainerStatsResultDto.GetSampledContainers()
    logLines := collectContainerLogsResultDto.GetLogLines()
    if changes+daemonEvents+sampledContainers+logLines == 0 {
        return
    }
    c.printLine(sharedservices.Tr(enums.AgentMessageEnum.X_DOCKER_SUMMARY_X_X_X_X_X_X, step,
        collectContainerStatesResultDto.GetContainers(), collectContainerStatesResultDto.GetRunningContainers(),
        changes, daemonEvents, sampledContainers, logLines))
}

func (c *RunAgentCommand) sendSpooledEvents() {
    const step = "events-send"
    sendSpooledEventsResultDto, err := sendspooledevents.SendSpooledEventsServiceGetInstance().Invoke(
        sendspooledevents.SendSpooledEventsDtoFromPrimitives(map[string]any{}),
    )
    if err != nil {
        c.printStepError(step, err)
        return
    }
    if c.lastErrorByStep[step] != "" {
        c.printLine(c.GetGreen(sharedservices.Tr(enums.AgentMessageEnum.X_BACKEND_REACHABLE_AGAIN, step)))
    }
    c.lastErrorByStep[step] = ""

    if sendSpooledEventsResultDto.GetSentBatches() > 0 || sendSpooledEventsResultDto.GetRejectedBatches() > 0 || sendSpooledEventsResultDto.GetDroppedBatches() > 0 {
        c.printLine(sharedservices.Tr(enums.AgentMessageEnum.X_X_EVENTS_IN_X_BATCHES_X_X_X, step,
            sendSpooledEventsResultDto.GetSentEvents(), sendSpooledEventsResultDto.GetSentBatches(),
            sendSpooledEventsResultDto.GetRejectedBatches(), sendSpooledEventsResultDto.GetDroppedBatches(),
            sendSpooledEventsResultDto.GetPendingBatches()))
    }
}

// printStepError errores de dominio en rojo tal cual; inesperados, ademas al log con traza. Solo si cambia.
func (c *RunAgentCommand) printStepError(step string, err error) {
    var agentConfigException *agentconfigexceptions.AgentConfigException
    var shipperException *shipperexceptions.ShipperException
    var fieldsException *sharedexceptions.FieldsException
    var dockerException *dockerexceptions.DockerException
    isDomainError := errors.As(err, &agentConfigException) || errors.As(err, &shipperException) || errors.As(err, &fieldsException) ||
        errors.As(err, &dockerException)
    if !isDomainError {
        c.LogException(err, "RunAgentCommand."+step)
    }
    if c.lastErrorByStep[step] == err.Error() {
        return
    }
    c.lastErrorByStep[step] = err.Error()
    c.LogWarning(err.Error(), "RunAgentCommand."+step)
    c.printLine(c.GetRed(sharedservices.Tr(enums.AgentMessageEnum.X_X, step, err.Error())))
}

func (c *RunAgentCommand) printStepWarningIfChanged(step string, warning string) {
    if c.lastErrorByStep[step] == warning {
        return
    }
    c.lastErrorByStep[step] = warning
    if warning != "" {
        c.LogWarning(warning, "RunAgentCommand."+step)
        c.printLine(c.GetYellow(sharedservices.Tr(enums.AgentMessageEnum.X_X, step, warning)))
    }
}

func (c *RunAgentCommand) printLine(line string) {
    fmt.Println(sharedservices.Tr(enums.AgentMessageEnum.CONSOLE_LINE_X_X, time.Now().UTC().Format(sharedenums.DateTimeFormatEnum.CONSOLE_DATE_TIME), line))
}

func (c *RunAgentCommand) getOnOff(isOn bool) string {
    if isOn {
        return enums.AgentMessageEnum.ON
    }
    return enums.AgentMessageEnum.OFF
}
