package exceptions

import "siem-backend/src/modules/shared/domain/enums"

// CvesException fallos controlados del modulo cves: no existe (404) o falta el id (400).
type CvesException struct {
    message string
    code    int
}

func (e *CvesException) Error() string {
    return e.message
}

func (e *CvesException) GetCode() int {
    return e.code
}

func NotFoundCustom(message string) *CvesException {
    return &CvesException{message: message, code: enums.ExceptionEnum.CODE_NOT_FOUND}
}

func BadRequestCustom(message string) *CvesException {
    return &CvesException{message: message, code: enums.ExceptionEnum.CODE_BAD_REQUEST}
}
