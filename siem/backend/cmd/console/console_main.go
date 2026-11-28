package main

import (
    "errors"
    "fmt"
    "os"
    "runtime/debug"
    "strings"

    "siem-backend/src/core/boot"
    "siem-backend/src/core/config"
    "siem-backend/src/console/application"

    "siem-backend/src/modules/shared/domain/enums"
    "siem-backend/src/modules/shared/infrastructure/components/uuid"
    "siem-backend/src/modules/shared/infrastructure/repositories/configuration"
    "siem-backend/src/modules/shared/infrastructure/commands"
)

const (
    // sin alias se muestra la ayuda
    defaultCommandAlias = "help"
    // argv[0] cuando el sistema no lo da
    defaultProgramName      = "console"
    unexpectedErrorLogTitle = "console-exception"
    traceLogKey             = "TRACE"
)

// ConsoleMain el console.php de task-php: ./console <alias> --clave=valor ... -> el command del alias.
// Sin el modo --class=... de task-php (invocar cualquier clase por reflexion): alli nadie lo usa.
type ConsoleMain struct {
    argv           []string
    commandConfigs []application.CommandConfig
}

func ConsoleMainGetInstance(argv []string, commandConfigs []application.CommandConfig) *ConsoleMain {
    boot.SetSapiNameCli()
    return &ConsoleMain{argv: argv, commandConfigs: commandConfigs}
}

// Exec un alias que no existe es un error de quien llama (sale con 1); un panic, uno inesperado (se loguea y sale con
// 2). En los dos casos el mensaje va a stderr, tambien en produccion.
func (m *ConsoleMain) Exec() {
    defer func() {
        if recovered := recover(); recovered != nil {
            err := fmt.Errorf("%v", recovered)
            m.printDebugError(err)
            m.logUnexpectedError(err)
            fmt.Fprintln(os.Stderr, config.Tr(enums.SharedMessageEnum.AN_UNEXPECTED_ERROR_HAS_OCCURRED))
            os.Exit(commands.EXIT_CODE_INFRASTRUCTURE_ERROR)
        }
    }()

    if err := m.invokeConsoleServiceWithArgs(); err != nil {
        fmt.Fprintln(os.Stderr, err.Error())
        os.Exit(commands.EXIT_CODE_DOMAIN_ERROR)
    }
}

func (m *ConsoleMain) invokeConsoleServiceWithArgs() error {
    alias := ""
    if len(m.argv) > 1 {
        alias = strings.TrimSpace(m.argv[1])
    }
    if alias == "" {
        alias = defaultCommandAlias
    }

    for _, commandConfig := range m.commandConfigs {
        if commandConfig.Alias != alias {
            continue
        }
        //a partir de la pos 2 en adelante son parametros de input
        var input []string
        if len(m.argv) > 2 {
            input = m.argv[2:]
        }
        commandConfig.Service(input).Run()
        return nil
    }
    return errors.New(config.Tr(enums.SharedMessageEnum.CONSOLE_COMMAND_NOT_FOUND, alias))
}

func (m *ConsoleMain) logUnexpectedError(err error) {
    errorUuid := uuid.GetInstance().GetUniqueIdWithPrefix("")
    config.Lgerr(err.Error(), unexpectedErrorLogTitle+" "+errorUuid, enums.LogEnum.TYPE_ERROR)
    config.Lgerr(string(debug.Stack()), unexpectedErrorLogTitle+" "+errorUuid+" "+traceLogKey, enums.LogEnum.TYPE_ERROR)
}

func (m *ConsoleMain) printDebugError(err error) {
    environmentReaderRawRepository := configuration.GetInstance()
    if environmentReaderRawRepository.IsProduction() || !environmentReaderRawRepository.IsDebug() {
        return
    }
    fmt.Printf("Exception: %s\nresponse: 500\n", err.Error())
}

// getArgvWithArgv0 os.Args con el alias en la posicion 1, como el $argv de PHP.
func getArgvWithArgv0() []string {
    if len(os.Args) == 0 {
        return []string{defaultProgramName}
    }
    return os.Args
}
