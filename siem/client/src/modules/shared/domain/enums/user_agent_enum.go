package enums

// UserAgentEnum el User-Agent que el agente manda al backend: "<APP_NAME>/<version>" (un nombre generico de cliente,
// nunca datos personales).
var UserAgentEnum = struct {
    NAME_VERSION_SEPARATOR string
}{
    NAME_VERSION_SEPARATOR: "/",
}
