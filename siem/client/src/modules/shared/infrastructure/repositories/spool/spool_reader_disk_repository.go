package spool

import (
    "encoding/json"
    "errors"
    "io/fs"
    "os"
    "path/filepath"
    "sort"
    "strings"

    sharedenums "siem-client/src/modules/shared/domain/enums"
    sharedservices "siem-client/src/modules/shared/domain/services"
    sharedexceptions "siem-client/src/modules/shared/domain/exceptions"
)

// SpoolReaderDiskRepository el spool: los lotes de eventos recogidos y aun no entregados. Un fichero
// <batch_uuid>.json por lote (lista JSON de eventos). El batch_uuid empieza por la hora en hex: ordenar por nombre es
// ordenar por antiguedad.
type SpoolReaderDiskRepository struct{}

func SpoolReaderDiskRepositoryGetInstance() *SpoolReaderDiskRepository {
    return &SpoolReaderDiskRepository{}
}

// GetAllSpoolBatchUuids todos los lotes pendientes, del mas antiguo al mas nuevo.
func (r *SpoolReaderDiskRepository) GetAllSpoolBatchUuids(spoolPath string) ([]string, error) {
    dirEntries, err := os.ReadDir(spoolPath)
    if errors.Is(err, fs.ErrNotExist) {
        return []string{}, nil
    }
    if err != nil {
        return nil, err
    }

    batchUuids := []string{}
    for _, dirEntry := range dirEntries {
        if dirEntry.IsDir() || !strings.HasSuffix(dirEntry.Name(), sharedenums.SpoolEnum.FILE_EXTENSION) {
            continue
        }
        batchUuids = append(batchUuids, strings.TrimSuffix(dirEntry.Name(), sharedenums.SpoolEnum.FILE_EXTENSION))
    }
    sort.Strings(batchUuids)
    return batchUuids, nil
}

// GetSpoolBatchEvents los eventos de un lote. error: *SpoolException si el fichero se lee pero no es una lista JSON de
// eventos (corrupto: no tiene arreglo); cualquier otro (disco, permisos) es de E/S y se puede reintentar.
func (r *SpoolReaderDiskRepository) GetSpoolBatchEvents(spoolPath string, batchUuid string) ([]map[string]any, error) {
    rawJson, err := os.ReadFile(filepath.Join(spoolPath, batchUuid+sharedenums.SpoolEnum.FILE_EXTENSION))
    if err != nil {
        return nil, err
    }
    events := []map[string]any{}
    if err := json.Unmarshal(rawJson, &events); err != nil {
        return nil, sharedexceptions.SpoolExceptionBadRequestCustom(
            sharedservices.Tr(sharedenums.SharedMessageEnum.SPOOL_BATCH_X_IS_NOT_VALID_JSON_X, batchUuid, err.Error()),
        )
    }
    return events, nil
}
