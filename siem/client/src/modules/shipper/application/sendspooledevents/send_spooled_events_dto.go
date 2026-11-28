package sendspooledevents

import (
    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/shipper/domain/enums"
)

type SendSpooledEventsDto struct {
    // lotes como mucho por pasada: con el backend recien vuelto, el spool se vacia en varias pasadas sin saturarlo
    maxBatches int
}

func SendSpooledEventsDtoFromPrimitives(primitives map[string]any) *SendSpooledEventsDto {
    maxBatches := sharedservices.GetInt(primitives, "maxBatches")
    if maxBatches < 1 {
        maxBatches = enums.ShipperLimitEnum.MAX_BATCHES_DEFAULT
    }
    return &SendSpooledEventsDto{maxBatches: maxBatches}
}

func (d *SendSpooledEventsDto) GetMaxBatches() int {
    return d.maxBatches
}
