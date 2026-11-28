package traits

import (
    sharedenums "siem-client/src/modules/shared/domain/enums"
    "siem-client/src/modules/shared/infrastructure/components/uuid"
    "siem-client/src/modules/shared/infrastructure/repositories/spool"

    "siem-client/src/modules/collectors/domain/services"
)

// EventsSpoolerTrait deja los eventos de una pasada en el spool, en lotes de como mucho maxEventsPerBatch (cada lote =
// un fichero del spool = un POST al backend). Lo embeben los colectores (hostmetrics, connections, docker,
// infraversions) para no repetir el bucle de lotes.
type EventsSpoolerTrait struct {
    uuidGenerator             *uuid.UuidGenerator
    spoolWriterDiskRepository *spool.SpoolWriterDiskRepository
    eventsBatcher             *services.EventsBatcher
}

func NewEventsSpoolerTrait() EventsSpoolerTrait {
    return EventsSpoolerTrait{
        uuidGenerator:             uuid.GetInstance(),
        spoolWriterDiskRepository: spool.SpoolWriterDiskRepositoryGetInstance(),
        eventsBatcher:             services.EventsBatcherGetInstance(),
    }
}

// SaveEventsInSpool devuelve cuantos lotes ha escrito. Error al primer lote que no se puede escribir (los anteriores
// ya estan en el spool).
func (t EventsSpoolerTrait) SaveEventsInSpool(spoolPath string, events []map[string]any, maxEventsPerBatch int) (int, error) {
    spooledBatches := 0
    for _, batchEvents := range t.eventsBatcher.GetBatches(events, maxEventsPerBatch) {
        if err := t.spoolWriterDiskRepository.SaveSpoolBatch(spoolPath, t.uuidGenerator.GetUniqueIdWithPrefix(sharedenums.SpoolEnum.BATCH_ID_PREFIX), batchEvents); err != nil {
            return spooledBatches, err
        }
        spooledBatches++
    }
    return spooledBatches, nil
}
