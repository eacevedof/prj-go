package runmigrations

import (
    "path/filepath"
    "slices"

    "siem-backend/src/core/boot"
    "siem-backend/src/core/config"

    sharedservices "siem-backend/src/modules/shared/domain/services"

    "siem-backend/src/modules/devops/domain/enums"
    "siem-backend/src/modules/devops/infrastructure/repositories"
)

// RunMigrationsService ejecuta, en orden de nombre, los .sql de database/migrations que no esten en la tabla
// migrations. Todos los pendientes de una ejecucion comparten batch (max(batch) + 1).
// ./console run-migrations
type RunMigrationsService struct {
    migrationsFilesReaderDiskRepository *repositories.MigrationsFilesReaderDiskRepository
    runMigrationsReaderSqliteRepository *repositories.RunMigrationsReaderSqliteRepository
    runMigrationsWriterSqliteRepository *repositories.RunMigrationsWriterSqliteRepository

    runMigrationsDto   *RunMigrationsDto
    sqlMigrationsFiles []string
    sqlFilesToBeRan    []string
    messages           []string
}

func RunMigrationsServiceGetInstance() *RunMigrationsService {
    return &RunMigrationsService{
        migrationsFilesReaderDiskRepository: repositories.MigrationsFilesReaderDiskRepositoryGetInstance(),
        runMigrationsReaderSqliteRepository: repositories.RunMigrationsReaderSqliteRepositoryGetInstance(),
        runMigrationsWriterSqliteRepository: repositories.RunMigrationsWriterSqliteRepositoryGetInstance(),
    }
}

// Invoke error: solo inesperados (un .sql que falla, la BD).
func (s *RunMigrationsService) Invoke(runMigrationsDto *RunMigrationsDto) (*RunMigrationsResultDto, error) {
    s.runMigrationsDto = runMigrationsDto

    if err := s.createMigrationsTableIfDoesNotExist(); err != nil {
        return nil, err
    }

    if err := s.loadMigrationsFiles(); err != nil {
        return nil, err
    }
    if len(s.sqlMigrationsFiles) == 0 {
        s.addMessage(enums.MigrationsMessageEnum.NO_MIGRATIONS_FILES_FOUND)
        return RunMigrationsResultDtoFromPrimitives(map[string]any{"messages": s.messages}), nil
    }

    if err := s.loadFilesToBeRan(); err != nil {
        return nil, err
    }
    if len(s.sqlFilesToBeRan) == 0 {
        s.addMessage(enums.MigrationsMessageEnum.NO_MIGRATIONS_FILES_TO_BE_RAN)
        return RunMigrationsResultDtoFromPrimitives(map[string]any{"messages": s.messages}), nil
    }

    if err := s.runMigrations(); err != nil {
        return nil, err
    }
    return RunMigrationsResultDtoFromPrimitives(map[string]any{"messages": s.messages}), nil
}

func (s *RunMigrationsService) createMigrationsTableIfDoesNotExist() error {
    doesMigrationsTableExist, err := s.runMigrationsReaderSqliteRepository.DoesMigrationsTableExist(enums.MigrationsEnum.MIGRATIONS_TABLE)
    if err != nil {
        return err
    }
    if doesMigrationsTableExist {
        s.addMessage(enums.MigrationsMessageEnum.MIGRATIONS_TABLE_ALREADY_EXISTS)
        return nil
    }
    s.addMessage(enums.MigrationsMessageEnum.CREATING_MIGRATIONS_TABLE)
    return s.runMigrationsWriterSqliteRepository.RunSqlFile(s.getPathSqlFile(enums.MigrationsEnum.CREATE_MIGRATIONS_TABLE_FILE))
}

func (s *RunMigrationsService) loadMigrationsFiles() error {
    sqlFileNames, err := s.migrationsFilesReaderDiskRepository.GetFileNamesByExtension(
        boot.BootPathsEnum.PATH_MIGRATIONS, enums.MigrationsEnum.SQL_FILE_EXTENSION,
    )
    if err != nil {
        return err
    }
    // la que crea la tabla de control va aparte (createMigrationsTableIfDoesNotExist)
    s.sqlMigrationsFiles = slices.DeleteFunc(sqlFileNames, func(sqlFileName string) bool {
        return sqlFileName == enums.MigrationsEnum.CREATE_MIGRATIONS_TABLE_FILE
    })
    return nil
}

func (s *RunMigrationsService) loadFilesToBeRan() error {
    ranMigrationsFiles, err := s.runMigrationsReaderSqliteRepository.GetRanMigrationsFiles()
    if err != nil {
        return err
    }
    var ranFilesNames []string
    for _, ranMigrationsFile := range ranMigrationsFiles {
        ranFilesNames = append(ranFilesNames, sharedservices.ToString(ranMigrationsFile[enums.MigrationsEnum.MIGRATION_FILE]))
    }

    for _, sqlFile := range s.sqlMigrationsFiles {
        if slices.Contains(ranFilesNames, sqlFile) {
            continue
        }
        s.sqlFilesToBeRan = append(s.sqlFilesToBeRan, sqlFile)
    }
    return nil
}

func (s *RunMigrationsService) runMigrations() error {
    maxBatch, err := s.runMigrationsReaderSqliteRepository.GetMaxBatch()
    if err != nil {
        return err
    }
    batch := maxBatch + 1
    s.addMessage(config.Tr(enums.MigrationsMessageEnum.RUNNING_MIGRATIONS_BATCH_X, batch))
    for _, sqlFile := range s.sqlFilesToBeRan {
        s.addMessage(config.Tr(enums.MigrationsMessageEnum.RUNNING_MIGRATION_X, sqlFile))
        if err := s.runMigrationsWriterSqliteRepository.RunMigrationFileAndSave(s.getPathSqlFile(sqlFile), sqlFile, batch); err != nil {
            return err
        }
        s.addMessage(config.Tr(enums.MigrationsMessageEnum.SAVED_MIGRATION_X, sqlFile))
    }
    return nil
}

func (s *RunMigrationsService) getPathSqlFile(sqlFile string) string {
    return filepath.Join(boot.BootPathsEnum.PATH_MIGRATIONS, sqlFile)
}

// addMessage traza para el ResultDto: el command la imprime y la deja en el log de debug.
func (s *RunMigrationsService) addMessage(message string) {
    s.messages = append(s.messages, message)
}
