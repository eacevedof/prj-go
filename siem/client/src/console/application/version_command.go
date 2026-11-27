package application

import (
    "fmt"

    "siem-client/src/modules/shared/infrastructure/commands"
    "siem-client/src/modules/shared/infrastructure/repositories/configuration"
)

// VersionCommand ./console version -> "siem-client v0.6.2 (2026-11-27)". La version es appVersion (unica fuente) y da
// nombre al instalable de make dist.
type VersionCommand struct {
    commands.AbstractConsoleCommand
}

func VersionCommandGetInstance(input []string) *VersionCommand {
    return &VersionCommand{AbstractConsoleCommand: commands.NewAbstractConsoleCommand(input)}
}

func (c *VersionCommand) Run() {
    environment := configuration.GetInstance()
    fmt.Printf("%s v%s (%s)\n", environment.GetAppName(), environment.GetAppVersion(), environment.GetAppVersionUpdate())
}
