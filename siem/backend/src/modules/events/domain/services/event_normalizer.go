package services

import (
    "encoding/json"
    "slices"
    "time"

    sharedenums "siem-backend/src/modules/shared/domain/enums"
    sharedservices "siem-backend/src/modules/shared/domain/services"

    "siem-backend/src/modules/events/domain/enums"
    "siem-backend/src/modules/events/domain/entities"
)

// EventNormalizer de un evento crudo del siem-client (un objeto JSON del lote) a un EventEntity valido: recorta
// longitudes, deduce tipo de source y gravedad, y corrige la fecha. Lo que no se puede salvar se descarta (nil): un
// evento malo no tumba el lote.
type EventNormalizer struct {
    eventSeverityResolver *EventSeverityResolver
}

func EventNormalizerGetInstance() *EventNormalizer {
    return &EventNormalizer{eventSeverityResolver: EventSeverityResolverGetInstance()}
}

// GetEventEntityOrNil nil si el evento no tiene un event_type conocido, source_name o mensaje (salvo un comando sin
// salida, que se anota con EventDefaultEnum.EMPTY_COMMAND_OUTPUT).
func (n *EventNormalizer) GetEventEntityOrNil(rawEvent map[string]any, projectId int, agentId int, receivedAt string) *entities.EventEntity {
    eventType := sharedservices.GetTrimmedString(rawEvent, enums.EventsKeyEnum.EVENT_TYPE)
    if !slices.Contains(enums.EventTypeEnum.VALUES, eventType) {
        return nil
    }

    sourceName := sharedservices.GetTrimmedString(rawEvent, enums.EventsKeyEnum.SOURCE_NAME)
    if sourceName == "" || len([]rune(sourceName)) > enums.EventsLimitEnum.SOURCE_NAME_MAX_LENGTH {
        return nil
    }

    message := n.getTruncated(sharedservices.GetTrimmedString(rawEvent, enums.EventsKeyEnum.MESSAGE), enums.EventsLimitEnum.MESSAGE_MAX_LENGTH)
    if message == "" && eventType == enums.EventTypeEnum.COMMAND_RESULT {
        message = enums.EventDefaultEnum.EMPTY_COMMAND_OUTPUT
    }
    if message == "" {
        return nil
    }

    attributes, attributesJson := n.getAttributesAndJsonOrEmpty(rawEvent[enums.EventsKeyEnum.ATTRIBUTES])
    exitCode := sharedservices.GetInt(rawEvent, enums.EventsKeyEnum.EXIT_CODE)
    return entities.EventEntityFromPrimitives(map[string]any{
        enums.EventsKeyEnum.PROJECT_ID:  projectId,
        enums.EventsKeyEnum.AGENT_ID:    agentId,
        enums.EventsKeyEnum.EVENT_TYPE:  eventType,
        enums.EventsKeyEnum.SEVERITY:    n.eventSeverityResolver.GetSeverity(eventType, message, exitCode, sharedservices.GetTrimmedString(rawEvent, enums.EventsKeyEnum.SEVERITY), attributes),
        enums.EventsKeyEnum.MESSAGE:     message,
        enums.EventsKeyEnum.SOURCE_TYPE: enums.SourceTypeByEventType[eventType],
        enums.EventsKeyEnum.SOURCE_NAME: sourceName,
        enums.EventsKeyEnum.FILE_PATH:   n.getTruncated(sharedservices.GetTrimmedString(rawEvent, enums.EventsKeyEnum.FILE_PATH), enums.EventsLimitEnum.FILE_PATH_MAX_LENGTH),
        enums.EventsKeyEnum.EXIT_CODE:   exitCode,
        enums.EventsKeyEnum.DURATION_MS: max(0, sharedservices.GetInt(rawEvent, enums.EventsKeyEnum.DURATION_MS)),
        enums.EventsKeyEnum.ATTRIBUTES:  attributesJson,
        enums.EventsKeyEnum.MONITOR_UUID: n.getMonitorUuid(attributes),
        enums.EventsKeyEnum.OCCURRED_AT: n.getOccurredAtOrReceivedAt(sharedservices.GetTrimmedString(rawEvent, enums.EventsKeyEnum.OCCURRED_AT), receivedAt),
        enums.EventsKeyEnum.RECEIVED_AT: receivedAt,
    })
}

// getAttributesAndJsonOrEmpty los attributes y su JSON compacto (lo que se guarda). Solo valen un objeto JSON que se
// pueda volver a serializar y no pase de EventsLimitEnum.ATTRIBUTES_MAX_BYTES: otra cosa son attributes no validos y
// se descartan (nil, ""), con el evento guardado igual. Es la regla del evento, no un error tragado: un evento malo
// no tumba el lote.
func (n *EventNormalizer) getAttributesAndJsonOrEmpty(rawAttributes any) (map[string]any, string) {
    attributes, isObject := rawAttributes.(map[string]any)
    if !isObject || len(attributes) == 0 {
        return nil, ""
    }
    attributesJson, err := json.Marshal(attributes)
    if err != nil || len(attributesJson) > enums.EventsLimitEnum.ATTRIBUTES_MAX_BYTES {
        return nil, ""
    }
    return attributes, string(attributesJson)
}

// getOccurredAtOrReceivedAt la hora del cliente si es una fecha valida y no viene del futuro (reloj descolocado).
func (n *EventNormalizer) getOccurredAtOrReceivedAt(occurredAt string, receivedAt string) string {
    occurredTime, err := time.Parse(sharedenums.DateTimeFormatEnum.FULL_DT, occurredAt)
    if err != nil {
        return receivedAt
    }
    receivedTime, err := time.Parse(sharedenums.DateTimeFormatEnum.FULL_DT, receivedAt)
    if err == nil && occurredTime.After(receivedTime.Add(time.Duration(enums.EventsLimitEnum.OCCURRED_AT_MAX_AHEAD_MINUTES) * time.Minute)) {
        return receivedAt
    }
    return occurredAt
}

func (n *EventNormalizer) getTruncated(text string, maxLength int) string {
    runes := []rune(text)
    if len(runes) <= maxLength {
        return text
    }
    return string(runes[:maxLength])
}

// getMonitorUuid attributes.monitor_uuid (lo pone el agente en los eventos de un monitor) para su columna; uno que no
// cabe en ella (no es un uuid de monitor) se ignora.
func (n *EventNormalizer) getMonitorUuid(attributes map[string]any) string {
    monitorUuid := sharedservices.GetTrimmedString(attributes, enums.MonitorAttributeEnum.MONITOR_UUID)
    if len(monitorUuid) > enums.EventsLimitEnum.MONITOR_UUID_MAX_LENGTH {
        return ""
    }
    return monitorUuid
}
