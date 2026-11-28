package enums

// AlertEmailFormatEnum como se montan el remitente, el asunto y el cuerpo del email de alerta ({0}... los rellena
// config.Tr).
var AlertEmailFormatEnum = struct {
    TITLE_FROM  string
    SUBJECT     string
    SERVER_INFO string
    HTML_BODY   string
}{
    // app (entorno)
    TITLE_FROM: "{0} ({1})",
    // etiqueta (entorno) maquina - asunto
    SUBJECT: "{0} ({1}) {2} - {3}",
    // nombre (ip)
    SERVER_INFO: "{0} ({1})",
    // color, fecha, cabecera, asunto, url base, detalle
    HTML_BODY: `
            <h3 style="color:{0};">[{1}] {2}: {3}</h3>
            <p><a href="{4}" target="_blank">{4}</a></p>
            <pre>{5}</pre>
        `,
}
