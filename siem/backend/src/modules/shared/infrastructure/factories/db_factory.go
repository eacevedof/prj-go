package factories

import (
    "database/sql"
    "errors"
    "sync"

    _ "modernc.org/sqlite"

    "siem-backend/src/modules/shared/domain/enums"
    "siem-backend/src/modules/shared/infrastructure/repositories/configuration"
)

const (
    sqliteDriverName = "sqlite"
    // claves foraneas (ON DELETE CASCADE), espera de 5 s ante un bloqueo, WAL y fsync normal (suficiente con WAL)
    sqliteDsnPragmas = "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
    // SQLite admite un escritor a la vez
    sqliteMaxOpenConnections = 1
)

// una conexion por fichero para todo el proceso (en PHP, un PDO por repositorio y peticion)
var (
    sqliteDbsByPath = map[string]*sql.DB{}
    sqliteDbsMutex  sync.Mutex
)

type DbFactory struct{}

func GetInstance() *DbFactory {
    return &DbFactory{}
}

// GetSqlitePdoByEnvConfiguration la BD del fichero de APP_SQLITE_PATH. Si el fichero no existe, SQLite lo crea (lo
// normal en el primer make migrate). Cada conexion lleva foreign_keys = ON (el ON DELETE CASCADE de tasks lo
// necesita). Una sola conexion abierta: SQLite admite un escritor a la vez y asi nunca responde "database is locked".
func (f *DbFactory) GetSqlitePdoByEnvConfiguration() (*sql.DB, error) {
    pathSqlite := configuration.GetInstance().GetSqlitePath()
    if pathSqlite == "" {
        return nil, errors.New(enums.SharedMessageEnum.MISSING_ENV_SQLITE_PATH)
    }

    sqliteDbsMutex.Lock()
    defer sqliteDbsMutex.Unlock()
    if sqliteDb, isOpen := sqliteDbsByPath[pathSqlite]; isOpen {
        return sqliteDb, nil
    }

    sqliteDb, err := sql.Open(sqliteDriverName, pathSqlite+sqliteDsnPragmas)
    if err != nil {
        return nil, err
    }
    sqliteDb.SetMaxOpenConns(sqliteMaxOpenConnections)
    sqliteDbsByPath[pathSqlite] = sqliteDb
    return sqliteDb, nil
}

// CloseAll cierra las conexiones abiertas (los tests, antes de borrar el fichero de su BD). Las cierra todas aunque
// alguna falle y devuelve los errores juntos.
func (f *DbFactory) CloseAll() error {
    sqliteDbsMutex.Lock()
    defer sqliteDbsMutex.Unlock()
    var closeErrors []error
    for pathSqlite, sqliteDb := range sqliteDbsByPath {
        closeErrors = append(closeErrors, sqliteDb.Close())
        delete(sqliteDbsByPath, pathSqlite)
    }
    return errors.Join(closeErrors...)
}
