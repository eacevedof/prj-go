package enums

// EventDefaultEnum valores con los que EventNormalizer completa un evento: el mensaje de un comando que termina sin
// salida (sin el, el evento se descartaria por no tener mensaje).
var EventDefaultEnum = struct {
    EMPTY_COMMAND_OUTPUT string
}{
    EMPTY_COMMAND_OUTPUT: "(no output)",
}
