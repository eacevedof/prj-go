package config

import (
    "bufio"
    "errors"
    "fmt"
    "io/fs"
    "os"
    "path/filepath"
    "regexp"
    "strings"

    "siem-client/src/core/boot"

    "siem-client/src/modules/shared/domain/enums"
    sharedservices "siem-client/src/modules/shared/domain/services"
    "siem-client/src/modules/shared/infrastructure/components/logger"
)

var (
    quotedEnvValuePattern = regexp.MustCompile(`^(["'])(.*)`)
    envCommentPattern     = regexp.MustCompile(`(^|\s+)#.*$`)
)

// AppbootLoadenv carga <root>/.env si existe y rellena con valores por defecto lo que falte: el .env es OPCIONAL
// (quien solo tiene el .exe no configura nada). Prioridad: variable REAL del OS > .env > defecto.
func AppbootLoadenv() error {
    pathEnv := filepath.Join(boot.BootPathsEnum.PATH_ROOT, ".env")
    if err := appbootLoadenvfile(pathEnv); err != nil {
        return err
    }
    return appbootSetdefaultenvkeys()
}

// Lgerr storage/logs/YYYY-MM-DD-<type>.log (mismo esquema que LogTrait/Logger).
func Lgerr(variable any, title string, logType string) {
    content, isString := variable.(string)
    if !isString {
        content = fmt.Sprintf("%+v", variable)
    }
    if title != "" {
        content = "(lgerr) <<  " + title + " >>\n" + content
    } else {
        content = "(lgerr)\n" + content
    }
    logger.GetInstance().WriteLog(logType+".log", content, boot.BootPathsEnum.PATH_LOGS)
}

// Tr reexporta sharedservices.Tr (el formateador puro vive en shared/domain).
func Tr(msgId string, args ...any) string {
    return sharedservices.Tr(msgId, args...)
}

// appbootLoadenvfile sin .env no pasa nada (es opcional); uno que existe y no se puede leer es un error.
func appbootLoadenvfile(pathEnv string) error {
    envFile, err := os.Open(pathEnv)
    if errors.Is(err, fs.ErrNotExist) {
        return nil
    }
    if err != nil {
        return err
    }
    defer envFile.Close()

    replacer := strings.NewReplacer(
        "%PATH_ROOT%", filepath.ToSlash(boot.BootPathsEnum.PATH_ROOT),
        "%PATH_SRC%", filepath.ToSlash(boot.BootPathsEnum.PATH_SRC),
    )

    scanner := bufio.NewScanner(envFile)
    for scanner.Scan() {
        line := scanner.Text()
        if strings.HasPrefix(strings.TrimSpace(line), "#") || !strings.Contains(line, "=") {
            continue
        }
        name, value, _ := strings.Cut(line, "=")
        name = strings.TrimSpace(name)
        if name == "" {
            continue
        }
        // la variable de entorno REAL (OS) gana sobre el fichero .env
        if _, isSet := os.LookupEnv(name); isSet {
            continue
        }
        if err := os.Setenv(name, replacer.Replace(appbootGetenvfilevalue(value))); err != nil {
            return err
        }
    }
    return scanner.Err()
}

// appbootGetenvfilevalue entre comillas se toma el interior literal; sin comillas se corta el comentario en linea.
func appbootGetenvfilevalue(rawValue string) string {
    value := strings.TrimSpace(rawValue)
    if matches := quotedEnvValuePattern.FindStringSubmatch(value); matches != nil {
        if closingIndex := strings.LastIndex(matches[2], matches[1]); closingIndex >= 0 {
            return matches[2][:closingIndex]
        }
    }
    return strings.TrimSpace(envCommentPattern.ReplaceAllString(value, ""))
}

// appbootSetdefaultenvkeys toda clave ausente o vacia toma su valor por defecto.
func appbootSetdefaultenvkeys() error {
    defaults := map[string]string{
        enums.AppEnvKeyEnum.APP_ENV: enums.AppEnvDefaultEnum.APP_ENV,
        enums.AppEnvKeyEnum.APP_DEBUG: enums.AppEnvDefaultEnum.APP_DEBUG,
        enums.AppEnvKeyEnum.APP_NAME: enums.AppEnvDefaultEnum.APP_NAME,
        enums.AppEnvKeyEnum.APP_DEFAULT_LANG: enums.AppEnvDefaultEnum.APP_DEFAULT_LANG,
        enums.AppEnvKeyEnum.APP_SIEM_REMOTE_CONFIG: enums.AppEnvDefaultEnum.APP_SIEM_REMOTE_CONFIG,
        enums.AppEnvKeyEnum.APP_LOG_PATH: boot.BootPathsEnum.PATH_LOGS,
        enums.AppEnvKeyEnum.APP_CONFIG_PATH:  boot.BootPathsEnum.PATH_CONFIG_FILE,
        enums.AppEnvKeyEnum.APP_SPOOL_PATH:   boot.BootPathsEnum.PATH_SPOOL,
        enums.AppEnvKeyEnum.APP_STATE_PATH:   boot.BootPathsEnum.PATH_STATE,
    }
    for key, value := range defaults {
        if strings.TrimSpace(os.Getenv(key)) != "" {
            continue
        }
        if err := os.Setenv(key, value); err != nil {
            return err
        }
    }
    return nil
}
