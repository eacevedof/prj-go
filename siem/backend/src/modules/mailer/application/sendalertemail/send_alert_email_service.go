package sendalertemail

import (
    "errors"
    "html"
    "strings"

    "siem-backend/src/core/config"

    "siem-backend/src/modules/shared/infrastructure/components/datetimer"
    "siem-backend/src/modules/shared/infrastructure/components/mailer"
    "siem-backend/src/modules/shared/infrastructure/components/server"
    "siem-backend/src/modules/shared/infrastructure/repositories/configuration"

    "siem-backend/src/modules/mailer/domain/enums"
)

// SendAlertEmailService email de alerta al equipo (error, amenaza de seguridad, warning, notice) a APP_EMAIL_TO.
// Sin APP_EMAIL_TO no envia (alertas desactivadas). No captura: si el envio falla escala, y quien lo usa
// (MailTrait) decide que hacer para no tapar el error original.
type SendAlertEmailService struct {
    dateTimer                      *datetimer.DateTimer
    funcMailer                     *mailer.FuncMailer
    serverIdentifier               *server.ServerIdentifier
    environmentReaderRawRepository *configuration.EnvironmentReaderRawRepository

    sendAlertEmailDto *SendAlertEmailDto
}

func SendAlertEmailServiceGetInstance() *SendAlertEmailService {
    return &SendAlertEmailService{
        dateTimer:                      datetimer.GetInstance(),
        funcMailer:                     mailer.GetInstance(),
        serverIdentifier:               server.GetInstance(),
        environmentReaderRawRepository: configuration.GetInstance(),
    }
}

func (s *SendAlertEmailService) Invoke(sendAlertEmailDto *SendAlertEmailDto) (*SendAlertEmailResultDto, error) {
    s.sendAlertEmailDto = sendAlertEmailDto
    if err := s.failIfWrongInput(); err != nil {
        return nil, err
    }

    emailTo := s.environmentReaderRawRepository.GetEmailTo()
    if emailTo == "" {
        return SendAlertEmailResultDtoFromPrimitives(map[string]any{"isSent": false, "emailTo": ""}), nil
    }

    environment := s.environmentReaderRawRepository.GetEnvironment()
    appName := s.environmentReaderRawRepository.GetAppName()
    emailFrom := s.environmentReaderRawRepository.GetEmailFrom()
    if emailFrom == "" {
        emailFrom = emailTo
    }
    s.funcMailer.SetSendmailPath(s.environmentReaderRawRepository.GetSendmailPath())
    s.funcMailer.SetFrom(emailFrom)
    s.funcMailer.SetTitleFrom(config.Tr(enums.AlertEmailFormatEnum.TITLE_FROM, appName, environment))
    s.funcMailer.AddTo(emailTo)
    s.funcMailer.SetSubject(s.getSubject(environment))
    s.funcMailer.SetContent(s.getHtmlBody())
    if err := s.funcMailer.Send(); err != nil {
        return nil, err
    }

    return SendAlertEmailResultDtoFromPrimitives(map[string]any{"isSent": true, "emailTo": emailTo}), nil
}

// failIfWrongInput la alerta la genera el codigo (MailTrait), no un usuario: un dato mal formado es un fallo de
// programacion.
func (s *SendAlertEmailService) failIfWrongInput() error {
    alertType := s.sendAlertEmailDto.GetAlertType()
    if _, isKnown := enums.AlertEmailTypeEnum.SUBJECT_TAGS[alertType]; !isKnown {
        return errors.New(config.Tr(enums.MailerMessageEnum.UNKNOWN_ALERT_TYPE_X, alertType))
    }
    if s.sendAlertEmailDto.GetSubject() == "" {
        return errors.New(enums.MailerMessageEnum.SUBJECT_IS_REQUIRED)
    }
    return nil
}

func (s *SendAlertEmailService) getSubject(environment string) string {
    subjectTag := enums.AlertEmailTypeEnum.SUBJECT_TAGS[s.sendAlertEmailDto.GetAlertType()]
    return config.Tr(enums.AlertEmailFormatEnum.SUBJECT, subjectTag, environment, s.getServerInfo(), s.sendAlertEmailDto.GetSubject())
}

// getServerInfo "nombre (ip)" de la maquina. La alerta sale aunque no se sepa (excepcion del servicio de alerta, vault
// ddd-structure): en su lugar va el motivo, para que quede anotado y no se pierda en silencio.
func (s *SendAlertEmailService) getServerInfo() string {
    serverName, err := s.serverIdentifier.GetServerName()
    if err != nil {
        return err.Error()
    }
    serverIp, err := s.serverIdentifier.GetServerIp()
    if err != nil {
        return config.Tr(enums.AlertEmailFormatEnum.SERVER_INFO, serverName, err.Error())
    }
    return config.Tr(enums.AlertEmailFormatEnum.SERVER_INFO, serverName, serverIp)
}

func (s *SendAlertEmailService) getHtmlBody() string {
    alertType := s.sendAlertEmailDto.GetAlertType()
    // en una sola pasada (no config.Tr): un "{n}" dentro del asunto o del detalle no se vuelve a sustituir
    return strings.NewReplacer(
        "{0}", enums.AlertEmailTypeEnum.COLORS[alertType],
        "{1}", s.dateTimer.GetNowDtIntoTargetTz(),
        "{2}", enums.AlertEmailTypeEnum.HEADINGS[alertType],
        "{3}", html.EscapeString(s.sendAlertEmailDto.GetSubject()),
        "{4}", html.EscapeString(s.environmentReaderRawRepository.GetBaseUrl()),
        "{5}", html.EscapeString(s.sendAlertEmailDto.GetDetails()),
    ).Replace(enums.AlertEmailFormatEnum.HTML_BODY)
}
