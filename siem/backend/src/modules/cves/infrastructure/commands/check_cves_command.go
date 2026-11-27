package commands

import (
    sharedcommands "siem-backend/src/modules/shared/infrastructure/commands"

    "siem-backend/src/modules/cves/application/checkcves"
)

// CheckCvesCommand ./console cve-check   una pasada de CVE ya (lo mismo que el worker de la API cada 4 h): cruza el
// inventario de infra con OSV, EPSS, KEV y endoflife.date e imprime el resumen (con los fallos de red, si los hay).
type CheckCvesCommand struct {
    sharedcommands.AbstractConsoleCommand
}

func CheckCvesCommandGetInstance(input []string) *CheckCvesCommand {
    return &CheckCvesCommand{AbstractConsoleCommand: sharedcommands.NewAbstractConsoleCommand(input)}
}

func (c *CheckCvesCommand) Run() {
    checkCvesResultDto, err := checkcves.CheckCvesServiceGetInstance().Invoke(checkcves.CheckCvesDtoFromPrimitives(map[string]any{}))
    if err != nil {
        c.ExitWithUnexpectedError(err, "CheckCvesCommand.Run")
    }
    c.PrintResult(checkCvesResultDto.ToArray())
}
