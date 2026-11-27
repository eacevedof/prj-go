package collectconnectionchanges

import sharedservices "siem-client/src/modules/shared/domain/services"

type CollectConnectionChangesDto struct {
    // true = muestrea ya, toque o no (./console connections-collect --force=1)
    isForced bool
}

func CollectConnectionChangesDtoFromPrimitives(primitives map[string]any) *CollectConnectionChangesDto {
    return &CollectConnectionChangesDto{isForced: sharedservices.GetInt(primitives, "isForced") == 1}
}

func (d *CollectConnectionChangesDto) IsForced() bool {
    return d.isForced
}
