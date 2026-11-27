package sendspooledevents

import sharedservices "siem-client/src/modules/shared/domain/services"

const MAX_BATCHES_DEFAULT = 20

type SendSpooledEventsDto struct {
    // lotes como mucho por pasada: con el backend recien vuelto, el spool se vacia en varias pasadas sin saturarlo
    maxBatches int
}

func SendSpooledEventsDtoFromPrimitives(primitives map[string]any) *SendSpooledEventsDto {
    maxBatches := sharedservices.GetInt(primitives, "maxBatches")
    if maxBatches < 1 {
        maxBatches = MAX_BATCHES_DEFAULT
    }
    return &SendSpooledEventsDto{maxBatches: maxBatches}
}

func (d *SendSpooledEventsDto) GetMaxBatches() int {
    return d.maxBatches
}
