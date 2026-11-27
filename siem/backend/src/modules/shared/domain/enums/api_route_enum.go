package enums

// ApiRouteEnum rutas de la API que se usan fuera del router: la de ingesta va en el .env de cada agente
// (APP_SIEM_ENDPOINT_URL = url base + INGEST_BATCHES), que dan el alta, la renovacion del token y /downloads.
var ApiRouteEnum = struct {
    INGEST_BATCHES string
    URL_SEPARATOR  string
}{
    INGEST_BATCHES: "/api/v1/ingest-batches",
    URL_SEPARATOR:  "/",
}
