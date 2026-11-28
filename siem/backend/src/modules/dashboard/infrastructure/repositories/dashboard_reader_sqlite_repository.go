package repositories

import (
    "fmt"

    sharedservices "siem-backend/src/modules/shared/domain/services"
    sharedrepositories "siem-backend/src/modules/shared/infrastructure/repositories"

    ingestenums "siem-backend/src/modules/ingest/domain/enums"

    "siem-backend/src/modules/dashboard/domain/enums"
)

// DashboardReaderSqliteRepository las lecturas agregadas que solo necesita el dashboard (contadores sobre events,
// ingest_queue y sources, tamaño de la BD). Las entidades las leen los repositorios de su modulo.
type DashboardReaderSqliteRepository struct {
    sharedrepositories.AbstractSqliteRepository
}

func DashboardReaderSqliteRepositoryGetInstance() *DashboardReaderSqliteRepository {
    return &DashboardReaderSqliteRepository{AbstractSqliteRepository: sharedrepositories.NewAbstractSqliteRepository()}
}

// GetQueueStatsByStatus por cada estado vivo de la cola (pending, failed): lotes, eventos y el lote mas antiguo.
func (r *DashboardReaderSqliteRepository) GetQueueStatsByStatus() ([]map[string]any, error) {
    sql := `
        -- getQueueStatsByStatus
        SELECT
            queue_status, COUNT(*) AS n_batches, COALESCE(SUM(events_count), 0) AS n_events,
            MIN(received_at) AS oldest_received_at
        FROM ` + "`app_ingest_queue`" + `
        WHERE 1=1
        AND queue_status IN (?, ?)
        GROUP BY queue_status
        `
    return r.Query(sql, ingestenums.QueueStatusEnum.PENDING, ingestenums.QueueStatusEnum.FAILED)
}

func (r *DashboardReaderSqliteRepository) GetEventsTotal() (int, error) {
    sql := `
        -- getEventsTotal
        SELECT
            COUNT(*) AS n_rows
        FROM ` + "`app_events`" + `
        `
    rows, err := r.Query(sql)
    return r.getFirstInt(rows, err, enums.DashboardKeyEnum.N_ROWS)
}

// GetDbSizeBytes paginas de la BD x su tamaño (sin contar el fichero -wal).
func (r *DashboardReaderSqliteRepository) GetDbSizeBytes() (int, error) {
    sql := `
        -- getDbSizeBytes
        SELECT
            page_count * page_size AS db_size_bytes
        FROM pragma_page_count(), pragma_page_size()
        `
    rows, err := r.Query(sql)
    return r.getFirstInt(rows, err, enums.DashboardKeyEnum.DB_SIZE_BYTES)
}

// GetEventsStatsByProjectIdSince eventos del proyecto desde occurredSince agrupados por gravedad (usa el indice
// idx_events_project_id_occurred_at).
func (r *DashboardReaderSqliteRepository) GetEventsStatsByProjectIdSince(projectId int, occurredSince string) ([]map[string]any, error) {
    sql := fmt.Sprintf(`
        -- getEventsStatsByProjectIdSince
        SELECT
            severity, COUNT(*) AS n_events
        FROM `+"`app_events`"+`
        WHERE 1=1
        AND project_id = %d
        AND occurred_at >= ?
        GROUP BY severity
        `, projectId)
    return r.Query(sql, occurredSince)
}

// GetEventsStatsByAgentIdSince lo mismo por agente (usa idx_events_agent_id_occurred_at).
func (r *DashboardReaderSqliteRepository) GetEventsStatsByAgentIdSince(agentId int, occurredSince string) ([]map[string]any, error) {
    sql := fmt.Sprintf(`
        -- getEventsStatsByAgentIdSince
        SELECT
            severity, COUNT(*) AS n_events
        FROM `+"`app_events`"+`
        WHERE 1=1
        AND agent_id = %d
        AND occurred_at >= ?
        GROUP BY severity
        `, agentId)
    return r.Query(sql, occurredSince)
}

// GetLastEventAtByProjectId el ultimo evento de cada proyecto, sin tocar events: lo guardan sus sources.
func (r *DashboardReaderSqliteRepository) GetLastEventAtByProjectId() (map[int]string, error) {
    sql := `
        -- getLastEventAtByProjectId
        SELECT
            a.project_id, MAX(s.last_event_at) AS last_event_at
        FROM ` + "`app_sources`" + ` s
        INNER JOIN ` + "`app_agents`" + ` a ON a.id = s.agent_id
        GROUP BY a.project_id
        `
    rows, err := r.Query(sql)
    if err != nil {
        return nil, err
    }
    lastEventAtByProjectId := map[int]string{}
    for _, row := range rows {
        lastEventAtByProjectId[sharedservices.ToInt(row[enums.DashboardKeyEnum.PROJECT_ID])] = sharedservices.ToString(row[enums.DashboardKeyEnum.LAST_EVENT_AT])
    }
    return lastEventAtByProjectId, nil
}

// getFirstInt el valor de la columna key de la primera fila (0 sin filas).
func (r *DashboardReaderSqliteRepository) getFirstInt(rows []map[string]any, err error, key string) (int, error) {
    if err != nil || len(rows) == 0 {
        return 0, err
    }
    return sharedservices.ToInt(rows[0][key]), nil
}
