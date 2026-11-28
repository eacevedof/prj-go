package logger

import (
    "os"
    "path/filepath"
    "strings"
    "sync"
    "time"
)

const (
    logsFolderPermissions = 0o777
    logFilePermissions    = 0o666
    defaultLogExtension   = "log"
    // el fichero de cada dia: YYYY-MM-DD-<nombre>.<ext>
    logFileDateFormat = "2006-01-02"
    // la marca de tiempo de cada entrada
    logEntryDateTimeFormat = "2006-01-02 15:04:05"
)

var writeLogMutex sync.Mutex

// Logger escribe en <logsPath>/YYYY-MM-DD-<nombre>.log. La carpeta la pasa quien llama (LogTrait, config.Lgerr): el
// componente no lee la configuracion de la app.
type Logger struct{}

func GetInstance() *Logger {
    return &Logger{}
}

func (l *Logger) WriteLog(filePath string, content string, logsPath string) {
    if logsPath == "" {
        return
    }
    if err := os.MkdirAll(logsPath, logsFolderPermissions); err != nil {
        return
    }
    logsFolderPath, err := filepath.Abs(logsPath)
    if err != nil {
        return
    }
    logFilePath := filepath.Join(logsFolderPath, filePath)
    finalDir := filepath.Dir(logFilePath)
    _ = os.MkdirAll(finalDir, logsFolderPermissions)

    ext := strings.TrimPrefix(filepath.Ext(logFilePath), ".")
    fileName := strings.TrimSuffix(filepath.Base(logFilePath), filepath.Ext(logFilePath))
    if ext == "" {
        ext = defaultLogExtension
    }

    // la app trabaja en UTC
    now := time.Now().UTC()
    logFilePath = filepath.Join(finalDir, now.Format(logFileDateFormat)+"-"+fileName+"."+ext)
    content = strings.TrimSpace(content)

    writeLogMutex.Lock()
    defer writeLogMutex.Unlock()
    logFile, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, logFilePermissions)
    if err != nil {
        return
    }
    defer logFile.Close()
    _, _ = logFile.WriteString("\n[" + now.Format(logEntryDateTimeFormat) + "]\n" + content)
}
