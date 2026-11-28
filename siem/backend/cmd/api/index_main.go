package main

import (
    "errors"
    "fmt"
    "net/http"
    "runtime/debug"
    "strings"

    "siem-backend/src/core/boot"
    "siem-backend/src/core/config"

    "siem-backend/src/modules/shared/domain/enums"
    "siem-backend/src/modules/shared/infrastructure/components/httprequester"
    "siem-backend/src/modules/shared/infrastructure/components/httpresponder"
    "siem-backend/src/modules/shared/infrastructure/components/uuid"
    "siem-backend/src/modules/shared/infrastructure/repositories/configuration"
    "siem-backend/src/modules/shared/infrastructure/controllers"
)

const (
    maxRequestBodyBytes = 8 << 20

    // titulos y claves de lo que IndexMain deja en el log de errores / debug
    unexpectedErrorLogTitle = "index-exception"
    debugErrorLogTitle      = "index-debug"
    postLogKey              = "POST"
    getLogKey               = "GET"
    traceLogKey             = "TRACE"
    exceptionLogKey         = "Exception"
)

// IndexMain front controller de la API (el public/index.php de task-php). Sin sesion ni vistas: solo JSON.
type IndexMain struct {
    // un solo router para todas las peticiones: compila los patrones de las rutas una vez, al arrancar
    apiRouter *boot.ApiRouter
}

func IndexMainGetInstance(routes []boot.Route) *IndexMain {
    return &IndexMain{apiRouter: boot.ApiRouterGetInstance(routes)}
}

func (m *IndexMain) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
    // un lote de ingesta son como mucho 2000 eventos: 8 MB sobran y nadie puede llenar la memoria con un body enorme
    request.Body = http.MaxBytesReader(responseWriter, request.Body, maxRequestBodyBytes)
    httpRequester := httprequester.GetInstance(request)
    defer func() {
        if recovered := recover(); recovered != nil {
            err := fmt.Errorf("%v", recovered)
            m.logDebugError(httpRequester, err)
            m.getUnexpectedErrorResponse(httpRequester, err).EchoHeadersAndBody(responseWriter)
        }
    }()

    m.getHttpResponder(httpRequester).EchoHeadersAndBody(responseWriter)
}

func (m *IndexMain) getHttpResponder(httpRequester *httprequester.HttpRequester) *httpresponder.HttpResponder {
    requestMethod := httpRequester.GetRequestMethod()
    if requestMethod == enums.HttpEnum.METHOD_OPTIONS {
        return m.getWithCommonHeaders(httpRequester, httpresponder.NoContent())
    }

    runData := m.apiRouter.GetRunData(requestMethod, httpRequester.GetRequestUri())
    if runData.Route == nil && len(runData.Allowed) == 0 {
        return m.getWithCommonHeaders(httpRequester, m.getErrorResponse(
            enums.ExceptionEnum.CODE_NOT_FOUND,
            config.Tr(enums.SharedMessageEnum.RESOURCE_NOT_FOUND),
            map[string]string{},
        ))
    }

    if runData.Route == nil {
        return m.getWithCommonHeaders(httpRequester, m.getErrorResponse(
            enums.ExceptionEnum.CODE_METHOD_NOT_ALLOWED,
            config.Tr(enums.SharedMessageEnum.METHOD_NOT_ALLOWED),
            map[string]string{enums.HttpEnum.HEADER_ALLOW: strings.ToUpper(strings.Join(runData.Allowed, ", "))},
        ))
    }

    if err := httpRequester.LoadJsonBodyIntoPost(); err != nil {
        return m.getWithCommonHeaders(httpRequester, m.getRequestBodyErrorResponse(err))
    }
    return m.getWithCommonHeaders(httpRequester, runData.Route.Controller(httpRequester, runData.Args))
}

// getWithCommonHeaders toda respuesta sale por aqui: las cabeceras comunes se suman a las del HttpResponder y se
// emiten juntas en EchoHeadersAndBody(), el unico punto que escribe la respuesta.
func (m *IndexMain) getWithCommonHeaders(httpRequester *httprequester.HttpRequester, httpResponder *httpresponder.HttpResponder) *httpresponder.HttpResponder {
    commonHeaders := m.getCorsHeaders(httpRequester)
    for key, value := range m.getSecurityHeaders() {
        commonHeaders[key] = value
    }
    return httpResponder.GetWithHeaders(commonHeaders)
}

func (m *IndexMain) getCorsHeaders(httpRequester *httprequester.HttpRequester) map[string]string {
    corsHeaders := map[string]string{}
    if origin := httpRequester.GetHeaderValueByKey(enums.HttpEnum.HEADER_ORIGIN); origin != "" {
        corsHeaders[enums.HttpEnum.HEADER_ACCESS_CONTROL_ALLOW_ORIGIN] = origin
        corsHeaders[enums.HttpEnum.HEADER_ACCESS_CONTROL_MAX_AGE] = "86400"
    }
    if httpRequester.GetRequestMethod() == enums.HttpEnum.METHOD_OPTIONS {
        corsHeaders[enums.HttpEnum.HEADER_ACCESS_CONTROL_ALLOW_METHODS] = "GET, POST, PUT, DELETE, OPTIONS"
        corsHeaders[enums.HttpEnum.HEADER_ACCESS_CONTROL_ALLOW_HEADERS] = "Content-Type, Accept, Accept-Language, Authorization, X-Time-Zone"
    }
    return corsHeaders
}

func (m *IndexMain) getSecurityHeaders() map[string]string {
    return map[string]string{
        enums.HttpEnum.HEADER_X_CONTENT_TYPE_OPTIONS: enums.HttpEnum.X_CONTENT_TYPE_OPTIONS_NOSNIFF,
        enums.HttpEnum.HEADER_REFERRER_POLICY:        enums.HttpEnum.REFERRER_POLICY_NO_REFERRER,
    }
}

// getUnexpectedErrorResponse el panic que nadie ha tratado: se loguea con un id y el cliente recibe ese id en un 500
// generico.
func (m *IndexMain) getUnexpectedErrorResponse(httpRequester *httprequester.HttpRequester, err error) *httpresponder.HttpResponder {
    errorUuid := uuid.GetInstance().GetUniqueIdWithPrefix("")
    sensitiveDataMasker := boot.SensitiveDataMaskerGetInstance()
    if post := httpRequester.GetPost(); len(post) > 0 {
        config.Lgerr(sensitiveDataMasker.GetMaskedArray(post), unexpectedErrorLogTitle+" "+errorUuid+" "+postLogKey, enums.LogEnum.TYPE_ERROR)
    }
    if get := httpRequester.GetGet(); len(get) > 0 {
        config.Lgerr(sensitiveDataMasker.GetMaskedArray(get), unexpectedErrorLogTitle+" "+errorUuid+" "+getLogKey, enums.LogEnum.TYPE_ERROR)
    }
    config.Lgerr(err.Error(), unexpectedErrorLogTitle+" "+errorUuid, enums.LogEnum.TYPE_ERROR)
    config.Lgerr(string(debug.Stack()), unexpectedErrorLogTitle+" "+errorUuid+" "+traceLogKey, enums.LogEnum.TYPE_ERROR)

    return m.getWithCommonHeaders(httpRequester, m.getErrorResponse(
        enums.ExceptionEnum.CODE_INTERNAL_SERVER_ERROR,
        config.Tr(enums.SharedMessageEnum.UNEXPECTED_ERROR_WITH_ID, errorUuid),
        map[string]string{},
    ))
}

func (m *IndexMain) logDebugError(httpRequester *httprequester.HttpRequester, err error) {
    environmentReaderRawRepository := configuration.GetInstance()
    if environmentReaderRawRepository.IsProduction() || !environmentReaderRawRepository.IsDebug() {
        return
    }

    config.Lgerr(map[string]any{
        exceptionLogKey: err.Error(),
        postLogKey:      httpRequester.GetPost(),
        getLogKey:       httpRequester.GetGet(),
    }, debugErrorLogTitle, enums.LogEnum.TYPE_DEBUG)
}

// getRequestBodyErrorResponse un body que pasa de maxRequestBodyBytes es un 413; uno que no se puede leer o no es un
// objeto JSON, un 400.
func (m *IndexMain) getRequestBodyErrorResponse(err error) *httpresponder.HttpResponder {
    var maxBytesError *http.MaxBytesError
    if errors.As(err, &maxBytesError) {
        return m.getErrorResponse(
            enums.ExceptionEnum.CODE_PAYLOAD_TOO_LARGE,
            config.Tr(enums.SharedMessageEnum.REQUEST_BODY_TOO_LARGE),
            map[string]string{},
        )
    }
    return m.getErrorResponse(
        enums.ExceptionEnum.CODE_BAD_REQUEST,
        config.Tr(enums.SharedMessageEnum.REQUEST_BODY_IS_NOT_A_JSON_OBJECT),
        map[string]string{},
    )
}

// getErrorResponse el envelope solo lleva textos: si aun asi no se pudiera codificar, al recover de ServeHTTP.
func (m *IndexMain) getErrorResponse(code int, errorMessage string, headers map[string]string) *httpresponder.HttpResponder {
    jsonBody, err := controllers.GetJsonEncoded(controllers.JsonEnvelope{
        Code:   code,
        Status: false,
        Errors: []string{errorMessage},
        Data:   []any{},
    })
    if err != nil {
        panic(err)
    }
    return httpresponder.Json(jsonBody, code, headers)
}
