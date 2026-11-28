package services

import (
    "fmt"
    "strings"
    "time"

    sharedenums "siem-client/src/modules/shared/domain/enums"
    sharedservices "siem-client/src/modules/shared/domain/services"

    collectorsenums "siem-client/src/modules/collectors/domain/enums"

    "siem-client/src/modules/docker/domain/enums"
    "siem-client/src/modules/docker/domain/entities"
)

// DockerEventBuilder monta los eventos de Docker con el contrato del backend: un mensaje legible para la tabla de
// eventos y los attributes con los datos sueltos. La gravedad no se manda: la decide el backend con los attributes.
// source_name = nombre del contenedor (cada contenedor es su propia fuente).
type DockerEventBuilder struct{}

func DockerEventBuilderGetInstance() *DockerEventBuilder {
    return &DockerEventBuilder{}
}

// GetContainerStateEvent "cont-web: running -> exited (exit 137, OOM killed) · image nginx".
func (b *DockerEventBuilder) GetContainerStateEvent(containerChangeEntity *entities.ContainerChangeEntity, occurredAt time.Time) map[string]any {
    containerEntity := containerChangeEntity.GetContainerEntity()
    attributes := map[string]any{
        enums.DockerAttributeEnum.CONTAINER_ID:  containerEntity.GetShortId(),
        enums.DockerAttributeEnum.IMAGE:         containerEntity.GetImage(),
        enums.DockerAttributeEnum.CHANGE_KIND:   containerChangeEntity.GetChangeKind(),
        enums.DockerAttributeEnum.STATUS:        containerEntity.GetStatus(),
        enums.DockerAttributeEnum.HEALTH:        containerEntity.GetHealth(),
        enums.DockerAttributeEnum.EXIT_CODE:     containerEntity.GetExitCode(),
        enums.DockerAttributeEnum.IS_OOM_KILLED: containerEntity.IsOomKilled(),
        enums.DockerAttributeEnum.RESTART_COUNT: containerEntity.GetRestartCount(),
    }
    if containerChangeEntity.GetPreviousStatus() != "" {
        attributes[enums.DockerAttributeEnum.PREVIOUS_STATUS] = containerChangeEntity.GetPreviousStatus()
        attributes[enums.DockerAttributeEnum.PREVIOUS_HEALTH] = containerChangeEntity.GetPreviousHealth()
    }

    exitCode := 0
    if containerEntity.IsExited() {
        exitCode = containerEntity.GetExitCode()
    }
    return map[string]any{
        collectorsenums.CollectorsKeyEnum.EVENT_TYPE:  enums.DockerEventTypeEnum.DOCKER_STATE,
        collectorsenums.CollectorsKeyEnum.SOURCE_NAME: containerEntity.GetName(),
        collectorsenums.CollectorsKeyEnum.MESSAGE:     b.getContainerStateMessage(containerChangeEntity),
        collectorsenums.CollectorsKeyEnum.EXIT_CODE:   exitCode,
        collectorsenums.CollectorsKeyEnum.OCCURRED_AT: occurredAt.UTC().Format(sharedenums.DateTimeFormatEnum.EVENT_DATE_TIME),
        collectorsenums.CollectorsKeyEnum.ATTRIBUTES:  attributes,
    }
}

func (b *DockerEventBuilder) getContainerStateMessage(containerChangeEntity *entities.ContainerChangeEntity) string {
    containerEntity := containerChangeEntity.GetContainerEntity()
    name := containerEntity.GetName()
    currentState := b.getStateLabel(containerEntity)
    image := enums.DockerFormatEnum.IMAGE_SUFFIX + containerEntity.GetImage()

    switch containerChangeEntity.GetChangeKind() {
    case enums.ContainerChangeKindEnum.STATUS_CHANGED:
        return fmt.Sprintf(enums.DockerFormatEnum.STATUS_CHANGED, name, containerChangeEntity.GetPreviousStatus(), currentState, image)
    case enums.ContainerChangeKindEnum.RESTARTED:
        return fmt.Sprintf(enums.DockerFormatEnum.RESTARTED, name, containerEntity.GetRestartCount(), currentState, image)
    case enums.ContainerChangeKindEnum.HEALTH_CHANGED:
        return fmt.Sprintf(enums.DockerFormatEnum.HEALTH_CHANGED, name, b.getOrNone(containerChangeEntity.GetPreviousHealth()), b.getOrNone(containerEntity.GetHealth()), image)
    case enums.ContainerChangeKindEnum.REMOVED:
        return fmt.Sprintf(enums.DockerFormatEnum.REMOVED, name, containerChangeEntity.GetPreviousStatus(), image)
    case enums.ContainerChangeKindEnum.APPEARED:
        return fmt.Sprintf(enums.DockerFormatEnum.APPEARED, name, currentState, image)
    }
    return fmt.Sprintf(enums.DockerFormatEnum.CURRENT_STATE, name, currentState, image)
}

// getStateLabel "exited (exit 137, OOM killed)", "running (unhealthy)".
func (b *DockerEventBuilder) getStateLabel(containerEntity *entities.ContainerEntity) string {
    stateDetails := []string{}
    if containerEntity.IsExited() {
        stateDetails = append(stateDetails, fmt.Sprintf(enums.DockerFormatEnum.EXIT_CODE, containerEntity.GetExitCode()))
    }
    if containerEntity.IsOomKilled() {
        stateDetails = append(stateDetails, enums.DockerFormatEnum.OOM_KILLED)
    }
    if containerEntity.GetHealth() != "" {
        stateDetails = append(stateDetails, containerEntity.GetHealth())
    }
    if len(stateDetails) == 0 {
        return containerEntity.GetStatus()
    }
    return fmt.Sprintf(enums.DockerFormatEnum.STATE_WITH_DETAILS, containerEntity.GetStatus(), strings.Join(stateDetails, enums.DockerFormatEnum.DETAILS_SEPARATOR))
}

// GetContainerStatsEvent "cpu 12.3% · mem 256.0 MiB / 7.7 GiB (3.3%) · net rx 1.2 MiB tx 300.0 KiB".
func (b *DockerEventBuilder) GetContainerStatsEvent(containerEntity *entities.ContainerEntity, containerStatsEntity *entities.ContainerStatsEntity, occurredAt time.Time) map[string]any {
    attributes := map[string]any{
        enums.DockerAttributeEnum.CONTAINER_ID:       containerEntity.GetShortId(),
        enums.DockerAttributeEnum.MEMORY_USAGE_BYTES: containerStatsEntity.GetMemoryUsageBytes(),
        enums.DockerAttributeEnum.MEMORY_LIMIT_BYTES: containerStatsEntity.GetMemoryLimitBytes(),
        enums.DockerAttributeEnum.MEMORY_PERCENT:     containerStatsEntity.GetMemoryPercent(),
        enums.DockerAttributeEnum.NET_RX_BYTES:       containerStatsEntity.GetNetRxBytes(),
        enums.DockerAttributeEnum.NET_TX_BYTES:       containerStatsEntity.GetNetTxBytes(),
    }
    cpuLabel := enums.DockerFormatEnum.CPU_NOT_AVAILABLE
    if containerStatsEntity.HasCpuPercent() {
        attributes[enums.DockerAttributeEnum.CPU_PERCENT] = containerStatsEntity.GetCpuPercent()
        cpuLabel = fmt.Sprintf(enums.DockerFormatEnum.CPU_PERCENT, containerStatsEntity.GetCpuPercent())
    }
    message := fmt.Sprintf(enums.DockerFormatEnum.STATS, cpuLabel,
        b.getBytesLabel(containerStatsEntity.GetMemoryUsageBytes()), b.getBytesLabel(containerStatsEntity.GetMemoryLimitBytes()),
        containerStatsEntity.GetMemoryPercent(),
        b.getBytesLabel(containerStatsEntity.GetNetRxBytes()), b.getBytesLabel(containerStatsEntity.GetNetTxBytes()))

    return map[string]any{
        collectorsenums.CollectorsKeyEnum.EVENT_TYPE:  enums.DockerEventTypeEnum.DOCKER_STATS,
        collectorsenums.CollectorsKeyEnum.SOURCE_NAME: containerEntity.GetName(),
        collectorsenums.CollectorsKeyEnum.MESSAGE:     message,
        collectorsenums.CollectorsKeyEnum.OCCURRED_AT: occurredAt.UTC().Format(sharedenums.DateTimeFormatEnum.EVENT_DATE_TIME),
        collectorsenums.CollectorsKeyEnum.ATTRIBUTES:  attributes,
    }
}

// GetContainerLogEvent una linea del log; file_path lleva el stream (stdout / stderr). Gravedad por palabras clave.
func (b *DockerEventBuilder) GetContainerLogEvent(containerEntity *entities.ContainerEntity, containerLogLineEntity *entities.ContainerLogLineEntity) map[string]any {
    return map[string]any{
        collectorsenums.CollectorsKeyEnum.EVENT_TYPE:  enums.DockerEventTypeEnum.DOCKER_LOG,
        collectorsenums.CollectorsKeyEnum.SOURCE_NAME: containerEntity.GetName(),
        collectorsenums.CollectorsKeyEnum.FILE_PATH:   containerLogLineEntity.GetStream(),
        collectorsenums.CollectorsKeyEnum.MESSAGE:     b.getTruncated(containerLogLineEntity.GetText()),
        collectorsenums.CollectorsKeyEnum.OCCURRED_AT: containerLogLineEntity.GetOccurredAt().UTC().Format(sharedenums.DateTimeFormatEnum.EVENT_DATE_TIME),
    }
}

// GetDaemonEvent un evento de GET /events tal cual: "container die cont-web (exitCode=137) · image nginx".
func (b *DockerEventBuilder) GetDaemonEvent(rawDaemonEvent map[string]any) map[string]any {
    eventType := sharedservices.GetTrimmedString(rawDaemonEvent, enums.DockerDaemonEventKeyEnum.TYPE)
    action := sharedservices.GetTrimmedString(rawDaemonEvent, enums.DockerDaemonEventKeyEnum.ACTION)
    actor, _ := rawDaemonEvent[enums.DockerDaemonEventKeyEnum.ACTOR].(map[string]any)
    actorAttributes, _ := actor[enums.DockerDaemonEventKeyEnum.ATTRIBUTES].(map[string]any)
    actorId := sharedservices.GetTrimmedString(actor, enums.DockerDaemonEventKeyEnum.ID)
    name := sharedservices.GetTrimmedString(actorAttributes, enums.DockerDaemonEventKeyEnum.NAME)
    image := sharedservices.GetTrimmedString(actorAttributes, enums.DockerDaemonEventKeyEnum.IMAGE)

    sourceName := enums.DockerDaemonEventEnum.DAEMON_SOURCE_NAME
    if eventType == enums.DockerDaemonEventEnum.CONTAINER_TYPE && name != "" {
        sourceName = name
    }
    attributes := map[string]any{
        enums.DockerAttributeEnum.TYPE:     eventType,
        enums.DockerAttributeEnum.ACTION:   action,
        enums.DockerAttributeEnum.ACTOR_ID: b.getShortId(actorId),
        enums.DockerAttributeEnum.NAME:     name,
        enums.DockerAttributeEnum.IMAGE:    image,
    }
    messageDetails := []string{}
    exitCode := 0
    if rawExitCode := sharedservices.GetTrimmedString(actorAttributes, enums.DockerDaemonEventKeyEnum.EXIT_CODE); rawExitCode != "" {
        exitCode = sharedservices.ToInt(rawExitCode)
        attributes[enums.DockerAttributeEnum.EXIT_CODE] = exitCode
        messageDetails = append(messageDetails, enums.DockerFormatEnum.DAEMON_EXIT_CODE+rawExitCode)
    }
    if signal := sharedservices.GetTrimmedString(actorAttributes, enums.DockerDaemonEventKeyEnum.SIGNAL); signal != "" {
        attributes[enums.DockerAttributeEnum.SIGNAL] = signal
        messageDetails = append(messageDetails, enums.DockerFormatEnum.DAEMON_SIGNAL+signal)
    }

    message := strings.TrimSpace(fmt.Sprintf(enums.DockerFormatEnum.DAEMON_EVENT, eventType, action, b.getOr(name, b.getShortId(actorId))))
    if len(messageDetails) > 0 {
        message += fmt.Sprintf(enums.DockerFormatEnum.DAEMON_DETAILS, strings.Join(messageDetails, enums.DockerFormatEnum.DETAILS_SEPARATOR))
    }
    if image != "" {
        message += enums.DockerFormatEnum.IMAGE_SUFFIX + image
    }

    occurredAt := time.Unix(int64(sharedservices.ToInt(rawDaemonEvent[enums.DockerDaemonEventKeyEnum.TIME])), 0)
    return map[string]any{
        collectorsenums.CollectorsKeyEnum.EVENT_TYPE:  enums.DockerEventTypeEnum.DOCKER_EVENT,
        collectorsenums.CollectorsKeyEnum.SOURCE_NAME: sourceName,
        collectorsenums.CollectorsKeyEnum.MESSAGE:     b.getTruncated(message),
        collectorsenums.CollectorsKeyEnum.EXIT_CODE:   exitCode,
        collectorsenums.CollectorsKeyEnum.OCCURRED_AT: occurredAt.UTC().Format(sharedenums.DateTimeFormatEnum.EVENT_DATE_TIME),
        collectorsenums.CollectorsKeyEnum.ATTRIBUTES:  attributes,
    }
}

// getBytesLabel en binario, como docker stats: 1.5 KiB, 256.0 MiB, 7.7 GiB.
func (b *DockerEventBuilder) getBytesLabel(bytes int64) string {
    units := enums.DockerFormatEnum.BYTE_UNITS
    value := float64(bytes)
    unitIndex := 0
    for value >= enums.DockerLimitEnum.BYTES_PER_KIBIBYTE && unitIndex < len(units)-1 {
        value /= enums.DockerLimitEnum.BYTES_PER_KIBIBYTE
        unitIndex++
    }
    if unitIndex == 0 {
        return fmt.Sprintf(enums.DockerFormatEnum.BYTES, bytes)
    }
    return fmt.Sprintf(enums.DockerFormatEnum.BYTES_WITH_UNIT, value, units[unitIndex])
}

func (b *DockerEventBuilder) getShortId(id string) string {
    if len(id) <= enums.DockerLimitEnum.SHORT_ID_LENGTH {
        return id
    }
    return id[:enums.DockerLimitEnum.SHORT_ID_LENGTH]
}

func (b *DockerEventBuilder) getOrNone(value string) string {
    return b.getOr(value, enums.DockerFormatEnum.NONE)
}

func (b *DockerEventBuilder) getOr(value string, fallback string) string {
    if value == "" {
        return fallback
    }
    return value
}

func (b *DockerEventBuilder) getTruncated(text string) string {
    runes := []rune(text)
    if len(runes) <= collectorsenums.CollectorsLimitEnum.MESSAGE_MAX_LENGTH {
        return text
    }
    return string(runes[:collectorsenums.CollectorsLimitEnum.MESSAGE_MAX_LENGTH])
}
