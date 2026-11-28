package controllers

import (
    "errors"

    "siem-backend/src/core/config"

    "siem-backend/src/modules/shared/domain/enums"
    "siem-backend/src/modules/shared/infrastructure/components/httprequester"
    "siem-backend/src/modules/shared/infrastructure/components/httpresponder"
    "siem-backend/src/modules/shared/infrastructure/exceptions"
)

// JsonEnvelope las claves de HttpEnum (KEY_CODE, KEY_STATUS, KEY_ERRORS, KEY_DATA) en un struct: asi salen en ese
// orden, como en task-php (un map saldria ordenado alfabeticamente).
type JsonEnvelope struct {
    Code   int      `json:"code"`
    Status bool     `json:"status"`
    Errors []string `json:"errors"`
    Data   any      `json:"data"`
}

// AbstractRestController base de los controllers REST. Envelope UNICO de respuesta, con el codigo tambien como
// status HTTP:
//
//    {"code": int, "status": bool, "errors": string[], "data": object|array}
type AbstractRestController struct {
    AbstractHttpController
}

func NewAbstractRestController(httpRequester *httprequester.HttpRequester) AbstractRestController {
    return AbstractRestController{AbstractHttpController: NewAbstractHttpController(httpRequester)}
}

func (c *AbstractRestController) RespondOk(data any) *httpresponder.HttpResponder {
    return c.getJsonResponse(enums.ExceptionEnum.CODE_OK, true, []string{}, data)
}

func (c *AbstractRestController) RespondErrors(code int, errorMessages []string) *httpresponder.HttpResponder {
    return c.getJsonResponse(code, false, errorMessages, []any{})
}

// RespondDomainError excepcion controlada (de dominio o FieldsException): su codigo 4xx y su mensaje viajan al
// cliente tal cual (una FieldsException ya trae en el mensaje el detalle por campo). El controller la distingue por
// su tipo.
func (c *AbstractRestController) RespondDomainError(controlledException exceptions.InterfaceException) *httpresponder.HttpResponder {
    return c.RespondErrors(controlledException.GetCode(), []string{controlledException.Error()})
}

// RespondUnexpectedError cualquier otra cosa: 500, se loguea con el metodo que fallo y no filtra su mensaje.
func (c *AbstractRestController) RespondUnexpectedError(err error, logTitle string) *httpresponder.HttpResponder {
    c.LogException(err, logTitle)
    c.SendMailOnThrowable(err, logTitle)
    return c.RespondErrors(
        enums.ExceptionEnum.CODE_INTERNAL_SERVER_ERROR,
        []string{config.Tr(enums.SharedMessageEnum.AN_UNEXPECTED_ERROR_HAS_OCCURRED)},
    )
}

func (c *AbstractRestController) getJsonResponse(code int, isSuccess bool, errorMessages []string, data any) *httpresponder.HttpResponder {
    headers := map[string]string{}
    // RFC 6750: un 401 indica al cliente el esquema que se espera
    if code == enums.ExceptionEnum.CODE_UNAUTHORIZED {
        headers[enums.HttpEnum.HEADER_WWW_AUTHENTICATE] = enums.HttpEnum.AUTH_SCHEME_BEARER
    }
    jsonBody, err := GetJsonEncoded(JsonEnvelope{Code: code, Status: isSuccess, Errors: errorMessages, Data: data})
    if err == nil {
        return httpresponder.Json(jsonBody, code, headers)
    }
    // lo que no se puede codificar es un 500 como cualquier otro; el 500 solo lleva textos: si ni eso se codifica,
    // al recover de IndexMain
    if code == enums.ExceptionEnum.CODE_INTERNAL_SERVER_ERROR {
        panic(err)
    }
    return c.RespondUnexpectedError(err, "AbstractRestController.getJsonResponse")
}

// RespondAccepted 202: lo recibido queda en cola y se procesa despues (ingest).
func (c *AbstractRestController) RespondAccepted(data any) *httpresponder.HttpResponder {
    return c.getJsonResponse(enums.ExceptionEnum.CODE_ACCEPTED, true, []string{}, data)
}

// RespondCreated 201: un alta desde el panel (proyecto, agente, monitor).
func (c *AbstractRestController) RespondCreated(data any) *httpresponder.HttpResponder {
    return c.getJsonResponse(enums.ExceptionEnum.CODE_CREATED, true, []string{}, data)
}

// RespondError para los controllers del panel, que comparten ramas: una excepcion controlada de cualquier modulo
// (todas cumplen InterfaceException: mensaje + codigo 4xx) viaja tal cual; cualquier otra cosa es un 500 que se loguea.
func (c *AbstractRestController) RespondError(err error, logTitle string) *httpresponder.HttpResponder {
    var controlledException exceptions.InterfaceException
    if errors.As(err, &controlledException) {
        return c.RespondDomainError(controlledException)
    }
    return c.RespondUnexpectedError(err, logTitle)
}
