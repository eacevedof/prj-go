package processingestqueue

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/application"

    "siem-backend/src/modules/ingest/domain/enums"
)

type ProcessIngestQueueDto struct {
    application.AbstractInputDto
    maxBatches int
}

func ProcessIngestQueueDtoFromPrimitives(primitives map[string]any) *ProcessIngestQueueDto {
    maxBatches := enums.IngestLimitEnum.MAX_BATCHES_DEFAULT
    // "" (opcion de consola sin pasar) cuenta como ausente
    if sharedservices.GetTrimmedString(primitives, "maxBatches") != "" {
        maxBatches = sharedservices.GetInt(primitives, "maxBatches")
    }
    return &ProcessIngestQueueDto{
        AbstractInputDto: application.NewAbstractInputDto(primitives),
        maxBatches:       maxBatches,
    }
}

func (d *ProcessIngestQueueDto) GetMaxBatches() int {
    return d.maxBatches
}
