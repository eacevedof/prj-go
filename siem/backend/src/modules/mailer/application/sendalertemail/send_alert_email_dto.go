package sendalertemail

import sharedservices "siem-backend/src/modules/shared/domain/services"

type SendAlertEmailDto struct {
    alertType string
    subject   string
    details   string
}

// SendAlertEmailDtoFromPrimitives alertType (AlertEmailTypeEnum), subject, details (texto plano: el servicio lo escapa)
func SendAlertEmailDtoFromPrimitives(primitives map[string]any) *SendAlertEmailDto {
    return &SendAlertEmailDto{
        alertType: sharedservices.GetTrimmedString(primitives, "alertType"),
        subject:   sharedservices.GetTrimmedString(primitives, "subject"),
        details:   sharedservices.GetTrimmedString(primitives, "details"),
    }
}

func (d *SendAlertEmailDto) GetAlertType() string {
    return d.alertType
}

func (d *SendAlertEmailDto) GetSubject() string {
    return d.subject
}

func (d *SendAlertEmailDto) GetDetails() string {
    return d.details
}
