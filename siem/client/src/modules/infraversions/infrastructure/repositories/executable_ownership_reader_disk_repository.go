package repositories

import (
    "path/filepath"

    "siem-client/src/modules/infraversions/domain/entities"
)

// ExecutableOwnershipReaderDiskRepository dueno y permisos de un ejecutable y de cada directorio hasta /, para que
// ExecutableTrustChecker decida si se puede lanzar. Lo que depende del sistema (leer el uid del dueno) va en
// executable_ownership_stat_linux.go / _other.go.
type ExecutableOwnershipReaderDiskRepository struct{}

func ExecutableOwnershipReaderDiskRepositoryGetInstance() *ExecutableOwnershipReaderDiskRepository {
    return &ExecutableOwnershipReaderDiskRepository{}
}

// GetResolvedExeAndOwnershipEntities el ejecutable sin enlaces simbolicos (es el que hay que lanzar: el comprobado) y
// el dueno y permisos de el y de cada directorio padre hasta /. Error si no existe, no se puede leer o en este sistema
// no se sabe leer el dueno.
func (r *ExecutableOwnershipReaderDiskRepository) GetResolvedExeAndOwnershipEntities(exe string) (string, []*entities.FileOwnershipEntity, error) {
    resolvedExe, err := filepath.EvalSymlinks(exe)
    if err != nil {
        return "", nil, err
    }
    resolvedExe, err = filepath.Abs(resolvedExe)
    if err != nil {
        return "", nil, err
    }

    fileOwnershipEntities := []*entities.FileOwnershipEntity{}
    for path := resolvedExe; ; path = filepath.Dir(path) {
        fileOwnershipPrimitives, err := r.getFileOwnershipPrimitives(path)
        if err != nil {
            return "", nil, err
        }
        fileOwnershipEntities = append(fileOwnershipEntities, entities.FileOwnershipEntityFromPrimitives(fileOwnershipPrimitives))
        if filepath.Dir(path) == path {
            break
        }
    }
    return resolvedExe, fileOwnershipEntities, nil
}
