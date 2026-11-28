package controllers

import (
    "errors"

    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/infrastructure/components/httprequester"
    "siem-backend/src/modules/shared/infrastructure/components/httpresponder"
    sharedcontrollers "siem-backend/src/modules/shared/infrastructure/controllers"
    sharedexceptions "siem-backend/src/modules/shared/infrastructure/exceptions"

    agentsexceptions "siem-backend/src/modules/agents/domain/exceptions"

    "siem-backend/src/modules/ingest/domain/enums"
    "siem-backend/src/modules/ingest/application/enqueueingestbatch"
    "siem-backend/src/modules/ingest/domain/exceptions"
)

// EnqueueIngestBatchRestController POST /api/v1/ingest-batches  (Bearer: api_token del agente)
//
//    body: {batch_uuid, agent: {host_name, host_os, client_version, client_path}, events: [{event_type, source_name, message, ...}]}
//    202: {batch_uuid, queued_events, is_duplicate}. "events" vacio = solo latido.
type EnqueueIngestBatchRestController struct {
    sharedcontrollers.AbstractRestController
}

func EnqueueIngestBatchRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *EnqueueIngestBatchRestController {
    return &EnqueueIngestBatchRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *EnqueueIngestBatchRestController) Invoke() *httpresponder.HttpResponder {
    enqueueIngestBatchResultDto, err := c.getEnqueueIngestBatchResultDto()
    if err == nil {
        return c.RespondAccepted(enqueueIngestBatchResultDto.ToArray())
    }

    var agentsException *agentsexceptions.AgentsException
    var ingestException *exceptions.IngestException
    var fieldsException *sharedexceptions.FieldsException
    switch {
    case errors.As(err, &agentsException):
        return c.RespondDomainError(agentsException)
    case errors.As(err, &ingestException):
        return c.RespondDomainError(ingestException)
    case errors.As(err, &fieldsException):
        return c.RespondDomainError(fieldsException)
    }
    return c.RespondUnexpectedError(err, "EnqueueIngestBatchRestController.Invoke")
}

func (c *EnqueueIngestBatchRestController) getEnqueueIngestBatchResultDto() (*enqueueingestbatch.EnqueueIngestBatchResultDto, error) {
    authAgentPrimitives, err := c.GetAuthAgentOrFail()
    if err != nil {
        return nil, err
    }

    httpRequester := c.GetHttpRequester()
    agentPrimitives, _ := httpRequester.GetPostValue(enums.IngestKeyEnum.AGENT, map[string]any{}).(map[string]any)
    eventsJson, eventsCount, err := c.getEventsJsonAndCount()
    if err != nil {
        return nil, err
    }
    return enqueueingestbatch.EnqueueIngestBatchServiceGetInstance().Invoke(
        enqueueingestbatch.EnqueueIngestBatchDtoFromPrimitives(sharedservices.MergePrimitives(
            httpRequester.GetMetadata(),
            authAgentPrimitives,
            map[string]any{
                "batchUuid":     httpRequester.GetPostString(enums.IngestKeyEnum.BATCH_UUID),
                "hostName":      sharedservices.GetTrimmedString(agentPrimitives, enums.IngestKeyEnum.HOST_NAME),
                "hostOs":        sharedservices.GetTrimmedString(agentPrimitives, enums.IngestKeyEnum.HOST_OS),
                "clientVersion": sharedservices.GetTrimmedString(agentPrimitives, enums.IngestKeyEnum.CLIENT_VERSION),
                "clientPath":    sharedservices.GetTrimmedString(agentPrimitives, enums.IngestKeyEnum.CLIENT_PATH),
                "eventsJson":    eventsJson,
                "eventsCount":   eventsCount,
            },
        )),
    )
}

// getEventsJsonAndCount el array "events" del body tal cual, serializado (un dto solo lleva primitivos), y cuantos
// trae. Sin "events" = 0 eventos (latido); si no es un array, -1 (lo rechaza el servicio con un 400).
func (c *EnqueueIngestBatchRestController) getEventsJsonAndCount() (string, int, error) {
    rawEvents := c.GetHttpRequester().GetPostValue(enums.IngestKeyEnum.EVENTS, []any{})
    events, isArray := rawEvents.([]any)
    if !isArray {
        return enums.IngestFormatEnum.EMPTY_EVENTS_JSON, enums.IngestLimitEnum.EVENTS_COUNT_NOT_AN_ARRAY, nil
    }
    eventsJson, err := sharedcontrollers.GetJsonEncoded(events)
    return eventsJson, len(events), err
}
