package spool

import (
    "encoding/json"
    "os"
    "path/filepath"

    sharedenums "siem-client/src/modules/shared/domain/enums"
)

type SpoolWriterDiskRepository struct{}

func SpoolWriterDiskRepositoryGetInstance() *SpoolWriterDiskRepository {
    return &SpoolWriterDiskRepository{}
}

// SaveSpoolBatch escritura atomica (temporal + rename): el lector nunca ve un lote a medio escribir.
func (r *SpoolWriterDiskRepository) SaveSpoolBatch(spoolPath string, batchUuid string, events []map[string]any) error {
    if err := os.MkdirAll(spoolPath, sharedenums.SpoolEnum.FOLDER_PERMISSIONS); err != nil {
        return err
    }
    rawJson, err := json.Marshal(events)
    if err != nil {
        return err
    }
    pathSpoolFile := filepath.Join(spoolPath, batchUuid+sharedenums.SpoolEnum.FILE_EXTENSION)
    pathTemporaryFile := pathSpoolFile + sharedenums.SpoolEnum.TEMPORARY_FILE_EXTENSION
    if err := os.WriteFile(pathTemporaryFile, rawJson, sharedenums.SpoolEnum.FILE_PERMISSIONS); err != nil {
        return err
    }
    return os.Rename(pathTemporaryFile, pathSpoolFile)
}

// DeleteSpoolBatch el backend ya tiene el lote (202).
func (r *SpoolWriterDiskRepository) DeleteSpoolBatch(spoolPath string, batchUuid string) error {
    return os.Remove(filepath.Join(spoolPath, batchUuid+sharedenums.SpoolEnum.FILE_EXTENSION))
}

// RenameSpoolBatchAsRejected el backend lo rechaza (400) o no se puede leer: deja de reintentarse pero queda en
// disco (<batch_uuid>.rejected) para mirarlo.
func (r *SpoolWriterDiskRepository) RenameSpoolBatchAsRejected(spoolPath string, batchUuid string) error {
    return os.Rename(
        filepath.Join(spoolPath, batchUuid+sharedenums.SpoolEnum.FILE_EXTENSION),
        filepath.Join(spoolPath, batchUuid+sharedenums.SpoolEnum.REJECTED_FILE_EXTENSION),
    )
}
