package commands

import (
    "errors"
    "os"

    sharedcommands "siem-client/src/modules/shared/infrastructure/commands"

    agentconfigexceptions "siem-client/src/modules/agentconfig/domain/exceptions"

    "siem-client/src/modules/infraversions/application/collectinfraversions"
)

// CollectInfraVersionsCommand ./console infra-versions-collect [--force=1]   una pasada del monitor infra_versions del
// panel (si le toca; con --force=1, ya): deja en el spool las piezas de infra que aparecen, cambian de version o se
// van desde la pasada anterior (la primera vez, todas). En results se ve el inventario que se ha mandado.
type CollectInfraVersionsCommand struct {
    sharedcommands.AbstractConsoleCommand
}

func CollectInfraVersionsCommandGetInstance(input []string) *CollectInfraVersionsCommand {
    return &CollectInfraVersionsCommand{AbstractConsoleCommand: sharedcommands.NewAbstractConsoleCommand(input)}
}

func (c *CollectInfraVersionsCommand) Run() {
    collectInfraVersionsResultDto, err := collectinfraversions.CollectInfraVersionsServiceGetInstance().Invoke(
        collectinfraversions.CollectInfraVersionsDtoFromPrimitives(map[string]any{
            "isForced": c.GetOptionValue("force"),
            "agentPid": os.Getpid(),
        }),
    )
    if err == nil {
        c.PrintResult(collectInfraVersionsResultDto.ToArray())
        return
    }

    var agentConfigException *agentconfigexceptions.AgentConfigException
    if errors.As(err, &agentConfigException) {
        c.ExitWithDomainError(agentConfigException)
    }
    c.ExitWithUnexpectedError(err, "CollectInfraVersionsCommand.Run")
}
