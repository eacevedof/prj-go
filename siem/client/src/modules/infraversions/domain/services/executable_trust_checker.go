package services

import (
    "siem-client/src/modules/infraversions/domain/enums"
    "siem-client/src/modules/infraversions/domain/entities"
)

// ExecutableTrustChecker decide si el agente (que corre como root) puede lanzar un ejecutable para pedirle la version.
// Solo si el fichero y TODOS sus directorios hasta / son de root y ni el grupo ni otros pueden escribirlos: si no, un
// usuario sin privilegios podria dejar su binario (~/node escuchando en un puerto) y conseguir que root lo ejecute.
type ExecutableTrustChecker struct{}

func ExecutableTrustCheckerGetInstance() *ExecutableTrustChecker {
    return &ExecutableTrustChecker{}
}

// IsTrusted fileOwnershipEntities = el ejecutable (ya sin enlaces simbolicos) primero y luego cada directorio padre
// hasta /. Vacio = no se ha podido leer: no es de fiar.
func (c *ExecutableTrustChecker) IsTrusted(fileOwnershipEntities []*entities.FileOwnershipEntity) bool {
    if len(fileOwnershipEntities) == 0 || !fileOwnershipEntities[0].IsRegularFile() {
        return false
    }
    for index, fileOwnershipEntity := range fileOwnershipEntities {
        if index > 0 && !fileOwnershipEntity.IsDir() {
            return false
        }
        if fileOwnershipEntity.GetOwnerUid() != enums.TrustedExecutableEnum.ROOT_UID {
            return false
        }
        if fileOwnershipEntity.GetPermissions()&enums.TrustedExecutableEnum.GROUP_OTHERS_WRITE_BITS != 0 {
            return false
        }
    }
    return true
}
