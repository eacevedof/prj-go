package services

import (
    "fmt"
    "strconv"
    "strings"
)

// Tr sustituye {0}, {1}... por los args. Siempre en ingles, el msgid tal cual. Es puro (sin config ni E/S): lo usan
// el dominio y el resto de capas; config.Tr lo reexporta para el framework heredado de task-go.
func Tr(msgId string, args ...any) string {
    msgChanged := strings.TrimSpace(msgId)
    if msgChanged == "" {
        return ""
    }
    for i, arg := range args {
        msgChanged = strings.ReplaceAll(msgChanged, "{"+strconv.Itoa(i)+"}", fmt.Sprint(arg))
    }
    return msgChanged
}
