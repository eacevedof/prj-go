package main

import (
    "errors"
    "fmt"
    "os"
    "runtime/debug"
    "strings"

    "siem-client/src/core/boot"
    "siem-client/src/core/config"
    "siem-client/src/console/application"

    sharedenums "siem-client/src/modules/shared/domain/enums"
    sharedservices "siem-client/src/modules/shared/domain/services"
    "siem-client/src/modules/shared/infrastructure/components/uuid"
    "siem-client/src/modules/shared/infrastructure/repositories/configuration"
    sharedcommands "siem-client/src/modules/shared/infrastructure/commands"
)

// ConsoleMain ./console <alias> --clave=valor ... -> el command del alias.
type ConsoleMain struct {
    argv           []string
    commandConfigs []application.CommandConfig
}

func ConsoleMainGetInstance(argv []string, commandConfigs []application.CommandConfig) *ConsoleMain {
    boot.SetSapiNameCli()
    boot.EnableConsoleColors()
    return &ConsoleMain{argv: argv, commandConfigs: commandConfigs}
}

func (m *ConsoleMain) Exec() {
    defer func() {
        if recovered := recover(); recovered != nil {
            err := fmt.Errorf("%v", recovered)
            debugError(err)
            onError(err)
            os.Exit(sharedcommands.EXIT_CODE_INFRASTRUCTURE_ERROR)
        }
    }()

    if err := m.invokeConsoleServiceWithArgs(); err != nil {
        debugError(err)
        onError(err)
        os.Exit(sharedcommands.EXIT_CODE_INFRASTRUCTURE_ERROR)
    }
}

func (m *ConsoleMain) invokeConsoleServiceWithArgs() error {
    alias := ""
    if len(m.argv) > 1 {
        alias = strings.TrimSpace(m.argv[1])
    }
    if alias == "" {
        alias = application.HELP_COMMAND_ALIAS
    }

    for _, commandConfig := range m.commandConfigs {
        if commandConfig.Alias != alias {
            continue
        }
        // a partir de la pos 2 en adelante son parametros de input
        var input []string
        if len(m.argv) > 2 {
            input = m.argv[2:]
        }
        commandConfig.Service(input).Run()
        return nil
    }
    return errors.New(sharedservices.Tr(sharedenums.SharedMessageEnum.NO_COMMAND_FOUND_FOR_ALIAS_X, alias))
}

func onError(err error) {
    errorUuid := uuid.GetInstance().GetUniqueIdWithPrefix("")
    config.Lgerr(err.Error(), "console-exception "+errorUuid, "error")
    config.Lgerr(string(debug.Stack()), "console-exception "+errorUuid+" TRACE", "error")
}

func debugError(err error) {
    environmentReaderRawRepository := configuration.GetInstance()
    if environmentReaderRawRepository.IsProduction() || !environmentReaderRawRepository.IsDebug() {
        fmt.Fprintln(os.Stderr, err.Error())
        return
    }
    fmt.Printf("Exception: %s\nresponse: 500\n", err.Error())
}
