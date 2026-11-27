package repositories

import (
    "errors"
    "io/fs"
    "os"
    "strings"
)

// SystemReleaseReaderDiskRepository la distribucion (/etc/os-release) y el kernel (/proc/sys/kernel/osrelease).
type SystemReleaseReaderDiskRepository struct{}

func SystemReleaseReaderDiskRepositoryGetInstance() *SystemReleaseReaderDiskRepository {
    return &SystemReleaseReaderDiskRepository{}
}

// GetFileText vacio si no existe (un contenedor minimo sin os-release); el resto de errores, error.
func (r *SystemReleaseReaderDiskRepository) GetFileText(path string) (string, error) {
    rawText, err := os.ReadFile(path)
    if errors.Is(err, fs.ErrNotExist) {
        return "", nil
    }
    if err != nil {
        return "", err
    }
    return strings.TrimSpace(string(rawText)), nil
}
