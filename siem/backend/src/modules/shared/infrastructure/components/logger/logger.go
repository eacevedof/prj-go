package logger

import (
    "os"
    "path/filepath"
    "regexp"
    "strings"
    "sync"
    "time"
)

// formatos de fecha del nombre del fichero y de cada entrada (los mismos que DateTimer: el componente no lo importa)
const (
    logFileDateFormat  = "2006-01-02"
    logEntryDateFormat = "2006-01-02 15:04:05"

    // carpetas y ficheros de log escribibles por cualquiera: el contenedor y quien entra por consola pueden ser otro
    // usuario
    logFolderPermissions = 0o777
    logFilePermissions   = 0o666
    defaultLogExtension  = "log"
    // un nombre que contiene "sql" va a un .sql (se abre con resaltado y se copia y lanza tal cual)
    sqlLogExtension = "sql"
)

// mismo fichero desde varias peticiones a la vez: las escrituras se serializan
var writeLogMutex sync.Mutex

var sqlMarginPattern = regexp.MustCompile(`(?m)^ {8}`)

// Logger escribe en <logsPath>/YYYY-MM-DD-<nombre>.<ext> (ext "sql" si el nombre contiene "sql"). La carpeta la pasa
// quien llama (BootPathsEnum.PATH_LOGS): el componente no lee la configuracion.
type Logger struct{}

func GetInstance() *Logger {
    return &Logger{}
}

func (l *Logger) WriteLog(filePath string, content string, logsPath string) {
    if logsPath == "" {
        return
    }
    if err := os.MkdirAll(logsPath, logFolderPermissions); err != nil {
        return
    }

    logsFolderPath, err := filepath.Abs(logsPath)
    if err != nil {
        return
    }
    logFilePath := filepath.Join(logsFolderPath, filePath)
    finalDirectoryPath := filepath.Dir(logFilePath)
    _ = os.MkdirAll(finalDirectoryPath, logFolderPermissions)

    fileExtension := strings.TrimPrefix(filepath.Ext(logFilePath), ".")
    fileName := strings.TrimSuffix(filepath.Base(logFilePath), filepath.Ext(logFilePath))
    if fileExtension == "" {
        fileExtension = defaultLogExtension
    }
    if strings.Contains(filePath, sqlLogExtension) {
        fileExtension = sqlLogExtension
    }

    // la app trabaja en UTC (date_default_timezone_set("UTC") en task-php)
    now := time.Now().UTC()
    logFilePath = filepath.Join(finalDirectoryPath, now.Format(logFileDateFormat)+"-"+fileName+"."+fileExtension)
    content = strings.TrimSpace(content)
    if fileExtension == sqlLogExtension {
        content = l.getNormalizedMarginForSql(content)
    }

    writeLogMutex.Lock()
    defer writeLogMutex.Unlock()
    _, statErr := os.Stat(logFilePath)
    isNewFile := os.IsNotExist(statErr)
    logFile, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, logFilePermissions)
    if err != nil {
        return
    }
    defer logFile.Close()
    _, _ = logFile.WriteString("\n[" + now.Format(logEntryDateFormat) + "]\n" + content)
    if isNewFile {
        _ = os.Chmod(logFilePath, logFilePermissions)
    }
}

func (l *Logger) getNormalizedMarginForSql(content string) string {
    return sqlMarginPattern.ReplaceAllString(content+"\n", "")
}
