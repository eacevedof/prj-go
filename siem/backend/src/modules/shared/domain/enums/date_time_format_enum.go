package enums

// DateTimeFormatEnum formatos de fecha en texto (layouts de Go). FULL_DT: UTC "YYYY-MM-DD HH:MM:SS", el de la BD y
// de la API (el mismo que datetimer.FORMAT_FULL_DT, aqui para que el dominio no dependa de infraestructura).
var DateTimeFormatEnum = struct {
    FULL_DT string
}{
    FULL_DT: "2006-01-02 15:04:05",
}
