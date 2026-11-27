package runduecommands

import sharedservices "siem-client/src/modules/shared/domain/services"

type RunDueCommandsDto struct {
    // true = lanza todos los comandos ya, toque o no (./console commands-run --force=1)
    isForced bool
}

func RunDueCommandsDtoFromPrimitives(primitives map[string]any) *RunDueCommandsDto {
    return &RunDueCommandsDto{isForced: sharedservices.GetInt(primitives, "isForced") == 1}
}

func (d *RunDueCommandsDto) IsForced() bool {
    return d.isForced
}
