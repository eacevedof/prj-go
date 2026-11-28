package enums

// AlertEmailTypeEnum tipos de email de alerta: cada uno con su etiqueta en el asunto, su cabecera y su color en el
// cuerpo.
const (
    alertTypeError          = "error"
    alertTypeSecurityThreat = "security_threat"
    alertTypeWarning        = "warning"
    alertTypeNotice         = "notice"
)

var AlertEmailTypeEnum = struct {
    ERROR           string
    SECURITY_THREAT string
    WARNING         string
    NOTICE          string

    SUBJECT_TAGS map[string]string
    HEADINGS     map[string]string
    COLORS       map[string]string
}{
    ERROR:           alertTypeError,
    SECURITY_THREAT: alertTypeSecurityThreat,
    WARNING:         alertTypeWarning,
    NOTICE:          alertTypeNotice,

    SUBJECT_TAGS: map[string]string{
        alertTypeError:          "[alert]",
        alertTypeSecurityThreat: "[alert]: Security Threat",
        alertTypeWarning:        "[warning]",
        alertTypeNotice:         "[notice]",
    },
    HEADINGS: map[string]string{
        alertTypeError:          "Error",
        alertTypeSecurityThreat: "Security Threat Alert",
        alertTypeWarning:        "Warning",
        alertTypeNotice:         "Notice",
    },
    COLORS: map[string]string{
        alertTypeError:          "#D60202",
        alertTypeSecurityThreat: "#D60202",
        alertTypeWarning:        "darkorange",
        alertTypeNotice:         "royalblue",
    },
}
