//go:build !linux

package repositories

import (
    "errors"
    "runtime"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/hostmetrics/domain/enums"
)

// getStatfsBytes fuera de Linux la metrica de disco no esta implementada (el agente la avisa una vez como no disponible).
func getStatfsBytes(path string) (float64, float64, float64, error) {
    return 0, 0, 0, errors.New(sharedservices.Tr(enums.HostMetricsMessageEnum.DISK_USAGE_NOT_SUPPORTED_ON_X, runtime.GOOS))
}
