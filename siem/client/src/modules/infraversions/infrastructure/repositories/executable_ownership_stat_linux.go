//go:build linux

package repositories

import (
    "errors"
    "os"
    "syscall"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/infraversions/domain/enums"
)

// getFileOwnershipPrimitives Lstat (la ruta ya viene sin enlaces): el uid del dueno sale de syscall.Stat_t.
func (r *ExecutableOwnershipReaderDiskRepository) getFileOwnershipPrimitives(path string) (map[string]any, error) {
    fileInfo, err := os.Lstat(path)
    if err != nil {
        return nil, err
    }
    stat, isStat := fileInfo.Sys().(*syscall.Stat_t)
    if !isStat {
        return nil, errors.New(sharedservices.Tr(enums.InfraVersionsMessageEnum.CANNOT_READ_OWNER_OF_X, path))
    }
    return map[string]any{
        enums.FileOwnershipKeyEnum.PATH:            path,
        enums.FileOwnershipKeyEnum.OWNER_UID:       int(stat.Uid),
        enums.FileOwnershipKeyEnum.PERMISSIONS:     int(fileInfo.Mode().Perm()),
        enums.FileOwnershipKeyEnum.IS_REGULAR_FILE: fileInfo.Mode().IsRegular(),
        enums.FileOwnershipKeyEnum.IS_DIR:          fileInfo.IsDir(),
    }, nil
}
