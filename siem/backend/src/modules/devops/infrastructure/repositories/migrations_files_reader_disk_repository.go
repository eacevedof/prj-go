package repositories

import (
    "os"
    "path/filepath"
    "slices"
)

// MigrationsFilesReaderDiskRepository los ficheros de la carpeta de migraciones (database/migrations).
type MigrationsFilesReaderDiskRepository struct{}

func MigrationsFilesReaderDiskRepositoryGetInstance() *MigrationsFilesReaderDiskRepository {
    return &MigrationsFilesReaderDiskRepository{}
}

// GetFileNamesByExtension los nombres de los ficheros (no carpetas) de pathMigrations con esa extension, por nombre.
func (r *MigrationsFilesReaderDiskRepository) GetFileNamesByExtension(pathMigrations string, fileExtension string) ([]string, error) {
    dirEntries, err := os.ReadDir(pathMigrations)
    if err != nil {
        return nil, err
    }

    var fileNames []string
    for _, dirEntry := range dirEntries {
        if dirEntry.IsDir() || filepath.Ext(dirEntry.Name()) != fileExtension {
            continue
        }
        fileNames = append(fileNames, dirEntry.Name())
    }
    slices.Sort(fileNames)
    return fileNames, nil
}
