package mailer

import (
    "bytes"
    "crypto/md5"
    "encoding/base64"
    "encoding/hex"
    "errors"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "time"

    "siem-backend/src/modules/shared/domain/enums"
)

// cabeceras MIME del email y de sus partes (RFC 2045/2046)
const (
    mimeVersionHeader           = "MIME-Version: 1.0"
    htmlContentTypeHeader       = "Content-Type: text/html; charset=\"UTF-8\""
    htmlPartContentTypeHeader   = "Content-Type: text/html; charset=UTF-8"
    multipartContentTypeHeader  = "Content-Type: multipart/mixed; boundary=\"%s\""
    attachmentContentTypeHeader = "Content-Type: %s; name=\"%s\""
    encoding8bitHeader          = "Content-Transfer-Encoding: 8bit"
    encoding7bitHeader          = "Content-Transfer-Encoding: 7bit"
    encodingBase64Header        = "Content-Transfer-Encoding: base64"
    attachmentDispositionHeader = "Content-Disposition: attachment; "
    mimePreamble                = "This is a MIME encoded message."
    boundaryDelimiter           = "--"
    // un adjunto sin tipo conocido
    defaultAttachmentMime = "application/octet-stream"
    // chunk_split() de PHP: lineas de 76 caracteres en base64 (RFC 2045)
    base64LineLength = 76
    base64LineBreak  = "\r\n"
)

// FuncMailer el mail() de PHP: html y adjuntos opcionales, entregado al comando de APP_SENDMAIL_PATH (el
// sendmail_path del php.ini). En local es el sendmail de busybox apuntando a Mailpit (docker/app/Dockerfile).
// Componente: no captura ni loguea, si no se puede enviar devuelve el error.
type FuncMailer struct {
    AbstractMailer
    boundary string
    // el comando que entrega el email (APP_SENDMAIL_PATH): lo pasa quien envia, el componente no lee la configuracion
    sendmailPath string
}

func GetInstance() *FuncMailer {
    return &FuncMailer{}
}

// SetSendmailPath "/usr/sbin/sendmail -t -i" o similar; vacio = el de por defecto (AppEnvDefaultEnum.SENDMAIL_PATH).
func (m *FuncMailer) SetSendmailPath(sendmailPath string) {
    m.sendmailPath = sendmailPath
}

func (m *FuncMailer) Send() error {
    if m.emailFrom == "" || len(m.emailsTo) == 0 {
        return errors.New(enums.SharedMessageEnum.MAILER_FROM_AND_TO_REQUIRED)
    }

    m.loadBoundary()
    m.loadHeaderFrom()
    m.loadHeaderMime()
    m.loadHeaderCc()
    m.loadHeaderBcc()

    content := m.getMultipart() + "\n"
    content += m.content + "\n"
    for _, attachment := range m.attachments {
        attachmentContent, err := m.getAttachment(attachment)
        if err != nil {
            return err
        }
        content += attachmentContent
    }

    return m.sendmail(strings.Join(m.emailsTo, ", "), m.subject, content, strings.Join(m.headers, "\n"))
}

// sendmail lo que hace mail(): To y Subject delante de las cabeceras, linea en blanco y el cuerpo, por stdin.
func (m *FuncMailer) sendmail(to string, subject string, content string, headers string) error {
    sendmailPath := m.sendmailPath
    if sendmailPath == "" {
        sendmailPath = enums.AppEnvDefaultEnum.SENDMAIL_PATH
    }
    sendmailCommand := strings.Fields(sendmailPath)

    message := "To: " + to + "\nSubject: " + subject + "\n" + headers + "\n\n" + content
    command := exec.Command(sendmailCommand[0], sendmailCommand[1:]...)
    command.Stdin = strings.NewReader(message)
    var stderr bytes.Buffer
    command.Stderr = &stderr
    if err := command.Run(); err != nil {
        return fmt.Errorf(enums.SharedMessageEnum.MAILER_SENDMAIL_FAILED, err, strings.TrimSpace(stderr.String()))
    }
    return nil
}

func (m *FuncMailer) loadBoundary() {
    if len(m.attachments) > 0 {
        uniqueId := md5.Sum([]byte(fmt.Sprint(time.Now().UnixNano())))
        m.boundary = hex.EncodeToString(uniqueId[:])
    }
}

func (m *FuncMailer) loadHeaderFrom() {
    // nombre entre comillas: sin ellas, lo que va entre parentesis ("app (local)") es un comentario y se pierde
    titleFrom := strings.ReplaceAll(m.titleFrom, "\"", "")
    m.headers = append(m.headers,
        "From: \""+titleFrom+"\" <"+m.emailFrom+">",
        "Return-Path: <"+m.emailFrom+">",
        "X-Sender: "+m.emailFrom,
    )
}

func (m *FuncMailer) loadHeaderMime() {
    headers := []string{
        mimeVersionHeader,
        htmlContentTypeHeader,
        encoding8bitHeader,
    }
    if m.boundary != "" {
        headers = []string{
            mimeVersionHeader,
            fmt.Sprintf(multipartContentTypeHeader, m.boundary),
            encoding7bitHeader,
            mimePreamble,
        }
    }
    m.headers = append(m.headers, headers...)
}

func (m *FuncMailer) loadHeaderCc() {
    if len(m.emailsCc) > 0 {
        m.headers = append(m.headers, "cc: "+strings.Join(m.emailsCc, ", "))
    }
}

func (m *FuncMailer) loadHeaderBcc() {
    if len(m.emailsBcc) > 0 {
        m.headers = append(m.headers, "bcc: "+strings.Join(m.emailsBcc, ", "))
    }
}

func (m *FuncMailer) getMultipart() string {
    if m.boundary == "" {
        return ""
    }
    return strings.Join([]string{
        boundaryDelimiter + m.boundary,
        htmlPartContentTypeHeader,
        encoding8bitHeader,
    }, "\n")
}

// getAttachment el adjunto en base64 entre sus boundaries. Un fichero vacio no se adjunta; uno ilegible es un error.
func (m *FuncMailer) getAttachment(attachment MailAttachment) (string, error) {
    content, err := os.ReadFile(attachment.Path)
    if err != nil {
        return "", err
    }
    if len(content) == 0 {
        return "", nil
    }

    mimeType := attachment.Mime
    if mimeType == "" {
        mimeType = defaultAttachmentMime
    }
    attachmentFileName := attachment.FileName
    if attachmentFileName == "" {
        attachmentFileName = filepath.Base(attachment.Path)
    }

    return strings.Join([]string{
        "",
        boundaryDelimiter + m.boundary,
        fmt.Sprintf(attachmentContentTypeHeader, mimeType, attachmentFileName),
        encodingBase64Header,
        attachmentDispositionHeader,
        m.getChunkSplit(base64.StdEncoding.EncodeToString(content), base64LineLength),
        boundaryDelimiter + m.boundary + boundaryDelimiter,
        "",
    }, "\n"), nil
}

// getChunkSplit chunk_split(): trozos de chunkLength con "\r\n" detras de cada uno.
func (m *FuncMailer) getChunkSplit(text string, chunkLength int) string {
    var chunks strings.Builder
    for start := 0; start < len(text); start += chunkLength {
        end := min(start+chunkLength, len(text))
        chunks.WriteString(text[start:end] + base64LineBreak)
    }
    return chunks.String()
}
