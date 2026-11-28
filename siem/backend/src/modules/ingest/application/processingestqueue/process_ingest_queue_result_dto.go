package processingestqueue

import sharedservices "siem-backend/src/modules/shared/domain/services"

// ProcessIngestQueuePrimitives lo que imprime ./console ingest-queue-process (claves en este orden).
type ProcessIngestQueuePrimitives struct {
    ProcessedBatches int `json:"processed_batches"`
    FailedBatches    int `json:"failed_batches"`
    InsertedEvents   int `json:"inserted_events"`
    SkippedEvents    int `json:"skipped_events"`
}

type ProcessIngestQueueResultDto struct {
    processedBatches int
    failedBatches    int
    insertedEvents   int
    skippedEvents    int
}

func ProcessIngestQueueResultDtoFromPrimitives(primitives map[string]any) *ProcessIngestQueueResultDto {
    return &ProcessIngestQueueResultDto{
        processedBatches: sharedservices.GetInt(primitives, "processedBatches"),
        failedBatches:    sharedservices.GetInt(primitives, "failedBatches"),
        insertedEvents:   sharedservices.GetInt(primitives, "insertedEvents"),
        skippedEvents:    sharedservices.GetInt(primitives, "skippedEvents"),
    }
}

func (d *ProcessIngestQueueResultDto) GetProcessedBatches() int {
    return d.processedBatches
}

func (d *ProcessIngestQueueResultDto) GetFailedBatches() int {
    return d.failedBatches
}

func (d *ProcessIngestQueueResultDto) GetInsertedEvents() int {
    return d.insertedEvents
}

func (d *ProcessIngestQueueResultDto) GetSkippedEvents() int {
    return d.skippedEvents
}

func (d *ProcessIngestQueueResultDto) ToArray() ProcessIngestQueuePrimitives {
    return ProcessIngestQueuePrimitives{
        ProcessedBatches: d.processedBatches,
        FailedBatches:    d.failedBatches,
        InsertedEvents:   d.insertedEvents,
        SkippedEvents:    d.skippedEvents,
    }
}
