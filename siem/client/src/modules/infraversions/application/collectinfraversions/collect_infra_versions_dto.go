package collectinfraversions

import sharedservices "siem-client/src/modules/shared/domain/services"

type CollectInfraVersionsDto struct {
    // true = inventaria ya, toque o no (./console infra-versions-collect --force=1)
    isForced bool
    // el pid del propio agente (lo pone el comando): sus sockets no son un programa del host
    agentPid int
}

func CollectInfraVersionsDtoFromPrimitives(primitives map[string]any) *CollectInfraVersionsDto {
    return &CollectInfraVersionsDto{
        isForced: sharedservices.GetInt(primitives, "isForced") == 1,
        agentPid: sharedservices.GetInt(primitives, "agentPid"),
    }
}

func (d *CollectInfraVersionsDto) IsForced() bool {
    return d.isForced
}

func (d *CollectInfraVersionsDto) GetAgentPid() int {
    return d.agentPid
}
