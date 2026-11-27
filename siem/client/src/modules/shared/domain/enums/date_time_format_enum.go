package enums

// DateTimeFormatEnum formatos de fecha de Go compartidos por los modulos.
var DateTimeFormatEnum = struct {
    // occurred_at de los eventos: UTC "YYYY-MM-DD HH:MM:SS" (el formato que espera el backend)
    EVENT_DATE_TIME string
    // fechas que se guardan en state/*.json (synced_at de la config remota)
    STATE_DATE_TIME string
    // la marca de tiempo de cada linea que imprime el agente por consola
    CONSOLE_DATE_TIME string
}{
    EVENT_DATE_TIME:   "2006-01-02 15:04:05",
    STATE_DATE_TIME:   "2006-01-02 15:04:05",
    CONSOLE_DATE_TIME: "2006-01-02 15:04:05",
}
