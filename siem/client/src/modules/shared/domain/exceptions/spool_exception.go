package exceptions

import "siem-client/src/modules/shared/domain/enums"

// SpoolException un lote del spool que se ha leido pero no es la lista JSON de eventos esperada (fichero corrupto): no
// tiene arreglo y se aparta. Un fallo de lectura del disco no es esta excepcion: se propaga tal cual y el lote sigue.
type SpoolException struct {
    message string
    code    int
}

func (e *SpoolException) Error() string {
    return e.message
}

func (e *SpoolException) GetCode() int {
    return e.code
}

func SpoolExceptionBadRequestCustom(message string) *SpoolException {
    return &SpoolException{message: message, code: enums.ExceptionEnum.CODE_BAD_REQUEST}
}
