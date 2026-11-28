package enums

// MonitorResourceKeyEnum piezas de la clave de recurso de un monitor (MonitorResourceKeyer): el separador de sus partes
// y el largo de la raiz de una ruta, que no se recorta ("/" o "C:\"), con los separadores de ruta que se quitan al final.
var MonitorResourceKeyEnum = struct {
    SEPARATOR           string
    UNIX_ROOT_LENGTH    int
    WINDOWS_ROOT_LENGTH int
    PATH_SEPARATORS     string
}{
    SEPARATOR:           "|",
    UNIX_ROOT_LENGTH:    1,
    WINDOWS_ROOT_LENGTH: 3,
    PATH_SEPARATORS:     `/\`,
}

// MonitorUuidEnum el prefijo de monitor_uuid ("mon-...").
var MonitorUuidEnum = struct {
    PREFIX string
}{
    PREFIX: "mon-",
}
