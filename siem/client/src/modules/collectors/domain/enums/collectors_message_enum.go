package enums

// CollectorsMessageEnum los avisos que el agente mete en la salida de un comando programado ({0}... los rellena
// sharedservices.Tr). En ingles, como el resto.
var CollectorsMessageEnum = struct {
    // el comando ni siquiera arranca: va como salida del evento (exit_code -1)
    CANNOT_START_X string
    // el comando se corta por tiempo: delante de su salida
    TIMEOUT_AFTER_X_S_X string
    // el comando termina sin escribir nada
    EMPTY_COMMAND_OUTPUT string
}{
    CANNOT_START_X:       "[cannot start] {0}",
    TIMEOUT_AFTER_X_S_X:  "[timeout after {0} s] {1}",
    EMPTY_COMMAND_OUTPUT: "(no output)",
}
