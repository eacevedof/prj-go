package services

import "siem-client/src/modules/infraversions/domain/enums"

// InfraFullRefreshScheduler cuando toca reenviar el inventario entero (action present) aunque no cambie nada: cada
// FULL_REFRESH_SECONDS desde el ultimo, para que el backend rehaga su foto aunque haya perdido eventos. La primera
// pasada (sin inventario anterior) no es un reenvio (todo sale como detected), pero cuenta como el ultimo.
type InfraFullRefreshScheduler struct{}

func InfraFullRefreshSchedulerGetInstance() *InfraFullRefreshScheduler {
    return &InfraFullRefreshScheduler{}
}

// GetFullRefreshAndLastFullUnix si esta pasada es un reenvio entero y el last_full_unix a guardar.
func (s *InfraFullRefreshScheduler) GetFullRefreshAndLastFullUnix(hasPreviousComponents bool, lastFullUnix int64, nowUnix int64) (bool, int64) {
    if !hasPreviousComponents {
        return false, nowUnix
    }
    if nowUnix-lastFullUnix >= enums.FULL_REFRESH_SECONDS {
        return true, nowUnix
    }
    return false, lastFullUnix
}
