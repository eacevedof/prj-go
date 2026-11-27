package enums

// InfraComponentAttributeEnum claves de attributes de un evento infra_component (monitor infra_versions del
// siem-client): una pieza de la infra del host (contenedor, servicio nativo o el propio sistema) con su version y si es
// visible desde fuera (is_exposed: escucha o publica un puerto en una IP que no es loopback). action dice que ha
// pasado desde la pasada anterior; is_initial marca el estado de partida. is_unavailable = 1 es el aviso del agente de
// que en su sistema no puede inventariar; lo manda una vez, no en cada pasada.
var InfraComponentAttributeEnum = struct {
    MONITOR_UUID        string
    MONITOR_TYPE        string
    ACTION              string
    IS_INITIAL          string
    ORIGIN              string
    PRODUCT             string
    VERSION             string
    PREVIOUS_VERSION    string
    NAME                string
    IMAGE               string
    EXE                 string
    IS_EXPOSED          string
    PREVIOUS_IS_EXPOSED string
    PORTS               string
    VERSION_SOURCE      string
    IS_UNAVAILABLE      string
}{
    MONITOR_UUID:        "monitor_uuid",
    MONITOR_TYPE:        "monitor_type",
    ACTION:              "action",
    IS_INITIAL:          "is_initial",
    ORIGIN:              "origin",
    PRODUCT:             "product",
    VERSION:             "version",
    PREVIOUS_VERSION:    "previous_version",
    NAME:                "name",
    IMAGE:               "image",
    EXE:                 "exe",
    IS_EXPOSED:          "is_exposed",
    PREVIOUS_IS_EXPOSED: "previous_is_exposed",
    PORTS:               "ports",
    VERSION_SOURCE:      "version_source",
    IS_UNAVAILABLE:      "is_unavailable",
}

// InfraComponentAttributeValueEnum valores de action y origin de un infra_component.
var InfraComponentAttributeValueEnum = struct {
    ACTION_DETECTED string
    ACTION_CHANGED  string
    ACTION_REMOVED  string
    ACTION_PRESENT  string
    ORIGIN_DOCKER   string
    ORIGIN_NATIVE   string
    ORIGIN_SYSTEM   string
}{
    ACTION_DETECTED: "detected",
    ACTION_CHANGED:  "changed",
    ACTION_REMOVED:  "removed",
    ACTION_PRESENT:  "present",
    ORIGIN_DOCKER:   "docker",
    ORIGIN_NATIVE:   "native",
    ORIGIN_SYSTEM:   "system",
}
