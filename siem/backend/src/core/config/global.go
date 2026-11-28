package config

import (
    "bufio"
    "errors"
    "fmt"
    "os"
    "path/filepath"
    "regexp"
    "strconv"
    "strings"

    "siem-backend/src/core/boot"

    "siem-backend/src/modules/shared/domain/enums"
    "siem-backend/src/modules/shared/infrastructure/components/logger"
)

var (
    quotedEnvValuePattern = regexp.MustCompile(`^(["'])(.*)`)
    envCommentPattern     = regexp.MustCompile(`(^|\s+)#.*$`)
)

// AppbootLoadenv carga <root>/.env y FALLA RUIDOSO si tras cargarlo falta alguna clave obligatoria. Sin .env la app
// arrancaria degradada en silencio. Las variables REALES del contenedor/OS cuentan: sin fichero pero con las claves
// en el entorno, arranca.
func AppbootLoadenv() error {
    pathEnv := filepath.Join(boot.BootPathsEnum.PATH_ROOT, ".env")
    if err := loadEnvFile(pathEnv); err != nil {
        return err
    }
    return failIfMissingRequiredEnvKeys(pathEnv)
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

// Tr el __() de task-php: sustituye {0}, {1}... por los args. El idioma de alli sale de $_REQUEST["lang"], que la API
// nunca rellena (y no hay src/Core/locale): siempre responde en ingles, el msgid tal cual. Aqui igual.
func Tr(msgId string, args ...any) string {
    translatedMessage := strings.TrimSpace(msgId)
    if translatedMessage == "" {
        return ""
    }
    for i, arg := range args {
        translatedMessage = strings.ReplaceAll(translatedMessage, "{"+strconv.Itoa(i)+"}", fmt.Sprint(arg))
    }
    return translatedMessage
}

// loadEnvFile sin fichero no es un error aqui: las claves pueden venir del entorno real (lo comprueba
// failIfMissingRequiredEnvKeys). Un fichero que no se puede leer o una variable que no se puede fijar, si.
func loadEnvFile(pathEnv string) error {
    envFile, err := os.Open(pathEnv)
    if errors.Is(err, os.ErrNotExist) {
        return nil
    }
    if err != nil {
        return err
    }
    defer envFile.Close()

    replacer := strings.NewReplacer(
        "%PATH_PUBLIC%", filepath.ToSlash(boot.BootPathsEnum.PATH_PUBLIC),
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

        // la variable de entorno REAL (contenedor/OS) gana sobre el fichero .env
        if _, isSet := os.LookupEnv(name); isSet {
            continue
        }
        if err := os.Setenv(name, replacer.Replace(getEnvFileValue(value))); err != nil {
            return err
        }
    }
    return scanner.Err()
}

// getEnvFileValue valor tal cual lo escribiria dotenv: entre comillas ("x" o 'x') se toma el interior literal;
// sin comillas se corta el comentario en linea (" # ..." o un valor que empieza por "#").
func getEnvFileValue(rawValue string) string {
    value := strings.TrimSpace(rawValue)
    if matches := quotedEnvValuePattern.FindStringSubmatch(value); matches != nil {
        // equivale a /^(["'])(.*)\1/: el interior hasta la ULTIMA comilla igual a la de apertura
        if closingIndex := strings.LastIndex(matches[2], matches[1]); closingIndex >= 0 {
            return matches[2][:closingIndex]
        }
    }
    return strings.TrimSpace(envCommentPattern.ReplaceAllString(value, ""))
}

func failIfMissingRequiredEnvKeys(pathEnv string) error {
    missingKeys := getMissingEnvKeys()
    if len(missingKeys) == 0 {
        return nil
    }

    reason := enums.SharedMessageEnum.ENV_FILE_LACKS_REQUIRED_KEYS
    if _, err := os.Stat(pathEnv); err != nil {
        reason = Tr(enums.SharedMessageEnum.ENV_FILE_X_IS_MISSING, pathEnv)
    }
    return errors.New(Tr(enums.SharedMessageEnum.REQUIRED_ENV_KEYS_X_NOT_SET_Y, strings.Join(missingKeys, ", "), reason))
}

// getMissingEnvKeys claves obligatorias ausentes o vacias.
func getMissingEnvKeys() []string {
    requiredKeys := []string{
        enums.AppEnvKeyEnum.APP_ENV,
        enums.AppEnvKeyEnum.APP_DOMAIN,
        enums.AppEnvKeyEnum.APP_SQLITE_PATH,
    }

    var missingKeys []string
    for _, key := range requiredKeys {
        if strings.TrimSpace(os.Getenv(key)) == "" {
            missingKeys = append(missingKeys, key)
        }
    }
    return missingKeys
}
