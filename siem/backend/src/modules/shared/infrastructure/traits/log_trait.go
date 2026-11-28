package traits

import (
    "fmt"
    "runtime/debug"
    "strings"
    "time"

    "siem-backend/src/core/boot"

    "siem-backend/src/modules/shared/domain/enums"
    "siem-backend/src/modules/shared/infrastructure/components/datetimer"
    "siem-backend/src/modules/shared/infrastructure/components/httprequester"
    "siem-backend/src/modules/shared/infrastructure/components/logger"
    "siem-backend/src/modules/shared/infrastructure/components/server"
)

// LogTrait logs de la app en storage/logs/YYYY-MM-DD-<nivel>.log.
// Cada entrada lleva la ip de quien la provoca (cliente HTTP, o "cli-<ip>" desde consola) y su nivel. La ip del
// cliente sale del HttpRequester de la peticion: quien no lo tiene (un repositorio) loguea "unknown" en la API.
type LogTrait struct {
    cliColorTrait CliColorTrait
    httpRequester *httprequester.HttpRequester
}

func NewLogTrait(httpRequester *httprequester.HttpRequester) LogTrait {
    return LogTrait{httpRequester: httpRequester}
}

func (t LogTrait) LogDebug(mixed any, title string) {
    t.writeLevelLog(enums.LogEnum.TYPE_DEBUG, enums.LogEnum.LEVEL_DEBUG, mixed, title)
}

func (t LogTrait) LogInfo(mixed any, title string) {
    t.writeLevelLog(enums.LogEnum.TYPE_INFO, enums.LogEnum.LEVEL_INFO, mixed, title)
}

func (t LogTrait) LogSql(sql string, title string) {
    t.writeLevelLog(enums.LogEnum.TYPE_SQL, enums.LogEnum.LEVEL_SQL, sql, title)
}

func (t LogTrait) LogWarning(mixed any, title string) {
    t.writeLevelLog(enums.LogEnum.TYPE_WARNING, enums.LogEnum.LEVEL_WARNING, mixed, title)
}

func (t LogTrait) LogError(mixed any, title string) {
    t.writeLevelLog(enums.LogEnum.TYPE_ERROR, enums.LogEnum.LEVEL_ERROR, mixed, title)
}

// LogException lo que va en todo error inesperado: tipo, mensaje y traza.
func (t LogTrait) LogException(err error, title string) {
    if title == "" {
        title = enums.LogEnum.LEVEL_ERROR
    }
    t.writeLevelLog(enums.LogEnum.TYPE_ERROR, enums.LogEnum.LEVEL_ERROR, strings.Join([]string{
        "ex type:\n\t" + fmt.Sprintf("%T", err),
        "ex message:\n\t" + err.Error(),
        "ex trace:\n\t" + string(debug.Stack()),
    }, "\n"), title)
}

// LogDebugCli solo en consola: al debug.log y ademas a pantalla con color (fecha, titulo, contenido).
func (t LogTrait) LogDebugCli(mixed any, title string) {
    if !boot.IsCli() {
        return
    }

    now := time.Now().UTC().Format(datetimer.FORMAT_FULL_DT)
    mixedAsString := t.getMixedAsString(mixed)
    logger.GetInstance().WriteLog(enums.LogEnum.TYPE_DEBUG, "["+now+"]["+title+"]\n"+mixedAsString, boot.BootPathsEnum.PATH_LOGS)
    fmt.Println(t.cliColorTrait.GetWhite("["+now+"]") + t.cliColorTrait.GetYellow("["+title+"]") + "\n" + t.cliColorTrait.GetGreen(mixedAsString))
}

func (t LogTrait) writeLevelLog(fileName string, level string, mixed any, title string) {
    // en task-php es ["host_ip" => ip] y el implode se queda solo con el valor
    content := []string{t.getRemoteClientIp()}
    if title != "" {
        content = append(content, title)
    }
    content = append(content, t.getMixedAsString(mixed))

    logger.GetInstance().WriteLog(fileName, "["+level+"] "+strings.Join(content, "\n"), boot.BootPathsEnum.PATH_LOGS)
}

// getRemoteClientIp la misma ip que llega a los dtos (HttpRequester.GetClientIp).
func (t LogTrait) getRemoteClientIp() string {
    if boot.IsCli() {
        // el log no debe fallar por no resolver la ip de la maquina (bloqueado 38): sin ip, "cli-unknown"
        serverIp, err := server.GetInstance().GetServerIp()
        if err != nil {
            return enums.LogEnum.CLI_CLIENT_IP_PREFIX + enums.LogEnum.UNKNOWN_CLIENT_IP
        }
        return enums.LogEnum.CLI_CLIENT_IP_PREFIX + serverIp
    }
    if t.httpRequester == nil {
        return enums.LogEnum.UNKNOWN_CLIENT_IP
    }
    if clientIp := t.httpRequester.GetClientIp(); clientIp != "" {
        return clientIp
    }
    return enums.LogEnum.UNKNOWN_CLIENT_IP
}

func (t LogTrait) getMixedAsString(mixed any) string {
    if text, isString := mixed.(string); isString {
        return text
    }
    return fmt.Sprintf("%+v", mixed)
}
