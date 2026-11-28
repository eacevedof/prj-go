package entities

import (
    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/infraversions/domain/enums"
)

// FileOwnershipEntity dueno y permisos de un fichero o directorio del disco: lo que hace falta para decidir si un
// ejecutable es de fiar (ExecutableTrustChecker). permissions = los 9 bits rwx (0o755).
type FileOwnershipEntity struct {
    path          string
    ownerUid      int
    permissions   int
    isRegularFile bool
    isDir         bool
}

// FileOwnershipEntityFromPrimitives claves de FileOwnershipKeyEnum. Un owner_uid que falta no es root:
// TrustedExecutableEnum.UNKNOWN_UID.
func FileOwnershipEntityFromPrimitives(primitives map[string]any) *FileOwnershipEntity {
    isRegularFile, _ := primitives[enums.FileOwnershipKeyEnum.IS_REGULAR_FILE].(bool)
    isDir, _ := primitives[enums.FileOwnershipKeyEnum.IS_DIR].(bool)
    return &FileOwnershipEntity{
        path:          sharedservices.GetTrimmedString(primitives, enums.FileOwnershipKeyEnum.PATH),
        ownerUid:      sharedservices.GetIntOrDefault(primitives, enums.FileOwnershipKeyEnum.OWNER_UID, enums.TrustedExecutableEnum.UNKNOWN_UID),
        permissions:   sharedservices.GetInt(primitives, enums.FileOwnershipKeyEnum.PERMISSIONS),
        isRegularFile: isRegularFile,
        isDir:         isDir,
    }
}

func (e *FileOwnershipEntity) GetPath() string {
    return e.path
}

func (e *FileOwnershipEntity) GetOwnerUid() int {
    return e.ownerUid
}

func (e *FileOwnershipEntity) GetPermissions() int {
    return e.permissions
}

func (e *FileOwnershipEntity) IsRegularFile() bool {
    return e.isRegularFile
}

func (e *FileOwnershipEntity) IsDir() bool {
    return e.isDir
}
