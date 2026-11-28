package collectfilelines

import (
    "slices"
    "time"

    sharedenums "siem-client/src/modules/shared/domain/enums"
    sharedservices "siem-client/src/modules/shared/domain/services"
    "siem-client/src/modules/shared/infrastructure/components/uuid"
    "siem-client/src/modules/shared/infrastructure/repositories/spool"
    "siem-client/src/modules/shared/infrastructure/repositories/state"

    agentconfigentities "siem-client/src/modules/agentconfig/domain/entities"
    agentconfigtraits "siem-client/src/modules/agentconfig/infrastructure/traits"

    "siem-client/src/modules/collectors/domain/enums"
    "siem-client/src/modules/collectors/domain/services"
    "siem-client/src/modules/collectors/infrastructure/repositories"
)

// CollectFileLinesService una pasada por las carpetas vigiladas: las lineas nuevas de cada fichero pasan al spool
// como eventos log_line, y se guarda hasta donde se leyo cada uno (state/file-offsets.json).
// Primero el spool y despues el estado: si el proceso muere entre medias, en el arranque se reenvian lineas (el
// backend ya las tiene: duplicado) pero nunca se pierden.
type CollectFileLinesService struct {
    agentconfigtraits.AgentConfigLoaderTrait

    uuidGenerator                    *uuid.UuidGenerator
    stateReaderJsonRepository        *state.StateReaderJsonRepository
    stateWriterJsonRepository        *state.StateWriterJsonRepository
    spoolWriterDiskRepository        *spool.SpoolWriterDiskRepository
    watchedFilesReaderDiskRepository *repositories.WatchedFilesReaderDiskRepository
    logLinesReaderDiskRepository     *repositories.LogLinesReaderDiskRepository
    collectedEventBuilder            *services.CollectedEventBuilder
    eventsBatcher                    *services.EventsBatcher

    collectFileLinesDto *CollectFileLinesDto
    offsetsByFilePath   map[string]int64
    initializedWatchers []string
    nextOffsets         map[string]int64
    events              []map[string]any
    filesRead           int
    missingFolders      []string
    unreadableFiles     []string
}

func CollectFileLinesServiceGetInstance() *CollectFileLinesService {
    return &CollectFileLinesService{
        AgentConfigLoaderTrait:           agentconfigtraits.NewAgentConfigLoaderTrait(),
        uuidGenerator:                    uuid.GetInstance(),
        stateReaderJsonRepository:        state.StateReaderJsonRepositoryGetInstance(),
        stateWriterJsonRepository:        state.StateWriterJsonRepositoryGetInstance(),
        spoolWriterDiskRepository:        spool.SpoolWriterDiskRepositoryGetInstance(),
        watchedFilesReaderDiskRepository: repositories.WatchedFilesReaderDiskRepositoryGetInstance(),
        logLinesReaderDiskRepository:     repositories.LogLinesReaderDiskRepositoryGetInstance(),
        collectedEventBuilder:            services.CollectedEventBuilderGetInstance(),
        eventsBatcher:                    services.EventsBatcherGetInstance(),
    }
}

// Invoke error: *AgentConfigException (400, 404) o uno inesperado (disco). Un fichero que no se puede leer no para
// la pasada: va en unreadable_files.
func (s *CollectFileLinesService) Invoke(collectFileLinesDto *CollectFileLinesDto) (*CollectFileLinesResultDto, error) {
    s.collectFileLinesDto = collectFileLinesDto

    agentConfigEntity, err := s.GetValidAgentConfigEntityOrFail()
    if err != nil {
        return nil, err
    }
    if err := s.loadState(); err != nil {
        return nil, err
    }

    occurredAt := time.Now().UTC().Format(sharedenums.DateTimeFormatEnum.EVENT_DATE_TIME)
    for _, watcherEntity := range agentConfigEntity.GetWatcherEntities() {
        if err := s.collectWatcher(watcherEntity, occurredAt); err != nil {
            return nil, err
        }
    }

    spooledBatches := 0
    for _, batchEvents := range s.eventsBatcher.GetBatches(s.events, agentConfigEntity.GetMaxEventsPerBatch()) {
        if err := s.spoolWriterDiskRepository.SaveSpoolBatch(s.GetSpoolPath(), s.uuidGenerator.GetUniqueIdWithPrefix(sharedenums.SpoolEnum.BATCH_ID_PREFIX), batchEvents); err != nil {
            return nil, err
        }
        spooledBatches++
    }
    if err := s.saveState(); err != nil {
        return nil, err
    }

    return CollectFileLinesResultDtoFromPrimitives(map[string]any{
        "filesRead":       s.filesRead,
        "linesCollected":  len(s.events),
        "spooledBatches":  spooledBatches,
        "missingFolders":  s.missingFolders,
        "unreadableFiles": s.unreadableFiles,
    }), nil
}

func (s *CollectFileLinesService) loadState() error {
    fileOffsetsState, err := s.stateReaderJsonRepository.GetState(s.GetStatePath(), enums.CollectorsStateFileEnum.FILE_OFFSETS)
    if err != nil {
        return err
    }

    s.offsetsByFilePath = map[string]int64{}
    rawOffsets, _ := fileOffsetsState[enums.CollectorsKeyEnum.OFFSETS].(map[string]any)
    for filePath, rawOffset := range rawOffsets {
        s.offsetsByFilePath[filePath] = int64(sharedservices.ToInt(rawOffset))
    }
    s.initializedWatchers = []string{}
    rawInitializedWatchers, _ := fileOffsetsState[enums.CollectorsKeyEnum.INITIALIZED_WATCHERS].([]any)
    for _, rawWatcherName := range rawInitializedWatchers {
        s.initializedWatchers = append(s.initializedWatchers, sharedservices.ToString(rawWatcherName))
    }

    s.nextOffsets = map[string]int64{}
    s.events = []map[string]any{}
    s.missingFolders = []string{}
    s.unreadableFiles = []string{}
    return nil
}

// collectWatcher un fichero que ya no esta deja de figurar en el estado (si vuelve, se lee desde el principio).
func (s *CollectFileLinesService) collectWatcher(watcherEntity *agentconfigentities.WatcherEntity, occurredAt string) error {
    if !s.watchedFilesReaderDiskRepository.DoesFolderExist(watcherEntity.GetPath()) {
        s.missingFolders = append(s.missingFolders, watcherEntity.GetPath())
        return nil
    }
    getFilePathsByPattern := s.watchedFilesReaderDiskRepository.GetFilePathsByPattern
    if watcherEntity.IsRecursive() {
        getFilePathsByPattern = s.watchedFilesReaderDiskRepository.GetFilePathsByPatternRecursively
    }
    filePaths, err := getFilePathsByPattern(watcherEntity.GetPath(), watcherEntity.GetPattern())
    if err != nil {
        return err
    }

    isFirstScan := !slices.Contains(s.initializedWatchers, watcherEntity.GetName())
    getStartOffset := s.getStartOffset
    if isFirstScan && watcherEntity.IsStartAtEnd() {
        getStartOffset = s.getStartOffsetAtEnd
    }
    for _, filePath := range filePaths {
        offset := getStartOffset(filePath)
        lines, nextOffset, err := s.logLinesReaderDiskRepository.GetLinesFromOffset(filePath, offset, enums.CollectorsLimitEnum.MAX_BYTES_PER_FILE_PER_ROUND)
        s.nextOffsets[filePath] = nextOffset
        if err != nil {
            s.unreadableFiles = append(s.unreadableFiles, filePath)
            continue
        }
        if len(lines) > 0 {
            s.filesRead++
        }
        for _, line := range lines {
            // match (un log_pattern del panel o un watcher local con match): solo las lineas que casan
            if !watcherEntity.IsLineMatching(line) {
                continue
            }
            s.events = append(s.events, s.collectedEventBuilder.GetWatcherLogLineEvent(watcherEntity, filePath, line, occurredAt))
        }
    }

    if isFirstScan {
        s.initializedWatchers = append(s.initializedWatchers, watcherEntity.GetName())
    }
    return nil
}

// getStartOffset hasta donde se leyo; un fichero nuevo, desde 0.
func (s *CollectFileLinesService) getStartOffset(filePath string) int64 {
    if offset, isKnown := s.offsetsByFilePath[filePath]; isKnown {
        return offset
    }
    return 0
}

// getStartOffsetAtEnd el primer escaneo con start_at=end: hasta donde se leyo; un fichero nuevo, desde su final (no se
// reenvia el historico que ya habia al instalar el agente).
func (s *CollectFileLinesService) getStartOffsetAtEnd(filePath string) int64 {
    if offset, isKnown := s.offsetsByFilePath[filePath]; isKnown {
        return offset
    }
    fileSize, err := s.watchedFilesReaderDiskRepository.GetFileSize(filePath)
    if err != nil {
        return 0
    }
    return fileSize
}

func (s *CollectFileLinesService) saveState() error {
    return s.stateWriterJsonRepository.SaveState(s.GetStatePath(), enums.CollectorsStateFileEnum.FILE_OFFSETS, map[string]any{
        enums.CollectorsKeyEnum.OFFSETS:              s.nextOffsets,
        enums.CollectorsKeyEnum.INITIALIZED_WATCHERS: s.initializedWatchers,
    })
}
