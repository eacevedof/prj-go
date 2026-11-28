package enums

import "os"

// SpoolEnum como se guardan los lotes que los colectores dejan en el spool (APP_SPOOL_PATH): b-<uuid>.json, escritos
// via <fichero>.tmp + rename; uno que el backend rechaza se aparta como <batch_uuid>.rejected.
var SpoolEnum = struct {
    BATCH_ID_PREFIX          string
    FILE_EXTENSION           string
    REJECTED_FILE_EXTENSION  string
    TEMPORARY_FILE_EXTENSION string
    FOLDER_PERMISSIONS       os.FileMode
    FILE_PERMISSIONS         os.FileMode
}{
    BATCH_ID_PREFIX:          "b-",
    FILE_EXTENSION:           ".json",
    REJECTED_FILE_EXTENSION:  ".rejected",
    TEMPORARY_FILE_EXTENSION: ".tmp",
    FOLDER_PERMISSIONS:       0o755,
    FILE_PERMISSIONS:         0o644,
}

// StateEnum como se guardan los ficheros de estado (APP_STATE_PATH): JSON indentado, escritos via <fichero>.tmp +
// rename.
var StateEnum = struct {
    JSON_INDENT              string
    TEMPORARY_FILE_EXTENSION string
    FOLDER_PERMISSIONS       os.FileMode
    FILE_PERMISSIONS         os.FileMode
}{
    JSON_INDENT:              "    ",
    TEMPORARY_FILE_EXTENSION: ".tmp",
    FOLDER_PERMISSIONS:       0o755,
    FILE_PERMISSIONS:         0o644,
}
