//go:build !linux

package repositories

import (
    "errors"
    "runtime"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/infraversions/domain/enums"
)

// getFileOwnershipPrimitives fuera de Linux no se comprueba el dueno: error, y el programa no se lanza (queda sin
// version). Tampoco se llega aqui: el inventario solo corre en Linux (fuera avisa is_unavailable).
func (r *ExecutableOwnershipReaderDiskRepository) getFileOwnershipPrimitives(path string) (map[string]any, error) {
    return nil, errors.New(sharedservices.Tr(enums.InfraVersionsMessageEnum.OWNERSHIP_CHECK_IS_NOT_SUPPORTED_ON_X, runtime.GOOS))
}
