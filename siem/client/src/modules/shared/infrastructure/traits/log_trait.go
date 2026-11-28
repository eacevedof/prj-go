package traits

import (
    "fmt"
    "runtime/debug"
    "strings"
    "time"

    "siem-client/src/core/boot"

    sharedenums "siem-client/src/modules/shared/domain/enums"
    "siem-client/src/modules/shared/infrastructure/components/logger"
    "siem-client/src/modules/shared/infrastructure/components/server"
)

// LogTrait logs de la app en storage/logs/YYYY-MM-DD-<nivel>.log. Cada entrada lleva "cli-<ip>" y su nivel.
type LogTrait struct {
    logger           *logger.Logger
    serverIdentifier *server.ServerIdentifier
    cliColorTrait    CliColorTrait
}

func NewLogTrait() LogTrait {
    return LogTrait{
        logger:           logger.GetInstance(),
        serverIdentifier: server.GetInstance(),
        cliColorTrait:    CliColorTrait{},
    }
}

func (t LogTrait) LogDebug(mixed any, title string) {
    t.writeLevelLog(sharedenums.LogEnum.DEBUG_FILE, sharedenums.LogEnum.DEBUG_LEVEL, mixed, title)
}

func (t LogTrait) LogInfo(mixed any, title string) {
    t.writeLevelLog(sharedenums.LogEnum.INFO_FILE, sharedenums.LogEnum.INFO_LEVEL, mixed, title)
}

func (t LogTrait) LogWarning(mixed any, title string) {
    t.writeLevelLog(sharedenums.LogEnum.WARNING_FILE, sharedenums.LogEnum.WARNING_LEVEL, mixed, title)
}

func (t LogTrait) LogError(mixed any, title string) {
    t.writeLevelLog(sharedenums.LogEnum.ERROR_FILE, sharedenums.LogEnum.ERROR_LEVEL, mixed, title)
}

// LogException lo que va en todo error inesperado: tipo, mensaje y traza.
func (t LogTrait) LogException(err error, title string) {
    if title == "" {
        title = sharedenums.LogEnum.ERROR_LEVEL
    }
    t.writeLevelLog(sharedenums.LogEnum.ERROR_FILE, sharedenums.LogEnum.ERROR_LEVEL, strings.Join([]string{
        "ex type:\n\t" + fmt.Sprintf("%T", err),
        "ex message:\n\t" + err.Error(),
        "ex trace:\n\t" + string(debug.Stack()),
    }, "\n"), title)
}

// LogDebugCli solo en consola: al debug.log y ademas a pantalla con color.
func (t LogTrait) LogDebugCli(mixed any, title string) {
    if !boot.IsCli() {
        return
    }
    now := time.Now().UTC().Format(sharedenums.DateTimeFormatEnum.CONSOLE_DATE_TIME)
    print := t.getMixedAsString(mixed)
    t.logger.WriteLog(sharedenums.LogEnum.DEBUG_FILE, "["+now+"]["+title+"]\n"+print, boot.BootPathsEnum.PATH_LOGS)
    fmt.Println(t.cliColorTrait.GetWhite("["+now+"]") + t.cliColorTrait.GetYellow("["+title+"]") + "\n" + t.cliColorTrait.GetGreen(print))
}

func (t LogTrait) writeLevelLog(fileName string, level string, mixed any, title string) {
    content := []string{sharedenums.LogEnum.CLI_ORIGIN_PREFIX + t.getLogOrigin()}
    if title != "" {
        content = append(content, title)
    }
    content = append(content, t.getMixedAsString(mixed))
    t.logger.WriteLog(fileName, "["+level+"] "+strings.Join(content, "\n"), boot.BootPathsEnum.PATH_LOGS)
}

// getLogOrigin la ip de la maquina; si no se resuelve, su nombre; si tampoco, UNKNOWN_ORIGIN (escribir un log no
// puede fallar por no saber de donde viene).
func (t LogTrait) getLogOrigin() string {
    if serverIp, err := t.serverIdentifier.GetServerIp(); err == nil {
        return serverIp
    }
    if serverName, err := t.serverIdentifier.GetServerName(); err == nil {
        return serverName
    }
    return sharedenums.LogEnum.UNKNOWN_ORIGIN
}

func (t LogTrait) getMixedAsString(mixed any) string {
    if text, isString := mixed.(string); isString {
        return text
    }
    return fmt.Sprintf("%+v", mixed)
}
