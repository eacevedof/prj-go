package repositories

import (
    "encoding/json"
    "fmt"
    "strings"

    sharedrepositories "siem-backend/src/modules/shared/infrastructure/repositories"

    "siem-backend/src/modules/events/domain/enums"
    "siem-backend/src/modules/events/domain/entities"
)

// tablas que usan los filtros y las facetas: events + su proyecto, su agente y su source
const eventsFromSql = `
        FROM ` + "`app_events`" + ` e
        INNER JOIN ` + "`app_projects`" + ` p ON p.id = e.project_id
        INNER JOIN ` + "`app_agents`" + ` a ON a.id = e.agent_id
        INNER JOIN ` + "`app_sources`" + ` s ON s.id = e.source_id`

// columna de cada campo filtrable (EventsFilterFieldEnum) y de cada faceta (EventsFacetFieldEnum). Los nombres de
// columna salen SOLO de estos mapas, nunca de la peticion.
var (
    columnsByFilterField = map[string]string{
        enums.EventsFilterFieldEnum.PROJECT_UUID: "p.project_uuid",
        enums.EventsFilterFieldEnum.AGENT_UUID:   "a.agent_uuid",
        enums.EventsFilterFieldEnum.SEVERITY:     "e.severity",
        enums.EventsFilterFieldEnum.EVENT_TYPE:   "e.event_type",
        enums.EventsFilterFieldEnum.SOURCE_TYPE:  "s.source_type",
        enums.EventsFilterFieldEnum.SOURCE_NAME:  "s.source_name",
        enums.EventsFilterFieldEnum.MONITOR_UUID: "e.monitor_uuid",
    }
    // columnas que pueden ir a NULL (los eventos que no son de un monitor): al excluir hay que conservarlos, porque
    // NULL NOT IN (...) no es verdadero y "excluir el monitor X" los quitaria todos
    nullableFilterColumns = map[string]bool{
        "e.monitor_uuid": true,
    }
    // faceta -> columna que se muestra y columna por la que se filtra (agente y proyecto: se ven por nombre, se filtran por uuid)
    columnsByFacetField = map[string][2]string{
        enums.EventsFacetFieldEnum.SEVERITY:     {"e.severity", "e.severity"},
        enums.EventsFacetFieldEnum.EVENT_TYPE:   {"e.event_type", "e.event_type"},
        enums.EventsFacetFieldEnum.SOURCE_TYPE:  {"s.source_type", "s.source_type"},
        enums.EventsFacetFieldEnum.SOURCE_NAME:  {"s.source_name", "s.source_name"},
        enums.EventsFacetFieldEnum.AGENT_NAME:   {"a.agent_name", "a.agent_uuid"},
        enums.EventsFacetFieldEnum.PROJECT_NAME: {"p.project_name", "p.project_uuid"},
    }
)

type EventsReaderSqliteRepository struct {
    sharedrepositories.AbstractSqliteRepository
}

func EventsReaderSqliteRepositoryGetInstance() *EventsReaderSqliteRepository {
    return &EventsReaderSqliteRepository{AbstractSqliteRepository: sharedrepositories.NewAbstractSqliteRepository()}
}

// GetEventsBySearch eventos mas recientes primero (por id: es el orden de llegada y usa la PK, sin ordenar la tabla).
func (r *EventsReaderSqliteRepository) GetEventsBySearch(eventsFilterEntity *entities.EventsFilterEntity, limit int, offset int) ([]map[string]any, error) {
    conditionsSql, params := r.getFilterSqlAndParams(eventsFilterEntity)
    sql := fmt.Sprintf(`
        -- getEventsBySearch
        SELECT
            e.id AS event_id, e.event_type, e.severity, e.message, e.file_path, e.exit_code, e.duration_ms,
            e.attributes, e.occurred_at, e.received_at,
            p.project_uuid, p.project_name,
            a.agent_uuid, a.agent_name,
            s.source_type, s.source_name
        %s
        WHERE 1=1
        %s
        ORDER BY e.id DESC
        LIMIT %d OFFSET %d
        `, eventsFromSql, conditionsSql, limit, offset)
    rows, err := r.Query(sql, params...)
    if err != nil {
        return nil, err
    }
    for _, row := range rows {
        attributes, err := r.getAttributesOrNil(row[enums.EventsKeyEnum.ATTRIBUTES])
        if err != nil {
            return nil, err
        }
        row[enums.EventsKeyEnum.ATTRIBUTES] = attributes
    }
    return rows, nil
}

// GetEventsCountByBucketAndSeverity para el histograma: cuantos eventos por tramo de bucketSeconds (bucket_unix =
// inicio del tramo, en segundos unix) y gravedad. Solo los tramos con eventos: los vacios los rellena el servicio.
func (r *EventsReaderSqliteRepository) GetEventsCountByBucketAndSeverity(eventsFilterEntity *entities.EventsFilterEntity, bucketSeconds int) ([]map[string]any, error) {
    conditionsSql, params := r.getFilterSqlAndParams(eventsFilterEntity)
    sql := fmt.Sprintf(`
        -- getEventsCountByBucketAndSeverity
        SELECT
            (CAST(strftime('%%s', e.occurred_at) AS INTEGER) / %d) * %d AS bucket_unix,
            e.severity,
            COUNT(*) AS n_events
        %s
        WHERE 1=1
        %s
        GROUP BY bucket_unix, e.severity
        ORDER BY bucket_unix ASC
        `, bucketSeconds, bucketSeconds, eventsFromSql, conditionsSql)
    return r.Query(sql, params...)
}

// GetTopValuesOfFacetFields los valores mas repetidos de cada faceta (EventsFacetFieldEnum) con los filtros aplicados,
// en una sola pasada: los eventos filtrados se leen una vez (CTE MATERIALIZED) y cada faceta agrupa sobre esa copia.
// Seis GROUP BY sobre la tabla eran seis lecturas del rango (4,3 s frente a 1,8 s sobre el bind-mount de Windows, medido
// 2026-11-28). Cada fila lleva su facet_field. Una faceta que no esta en el mapa se ignora (no se compone SQL con ella).
func (r *EventsReaderSqliteRepository) GetTopValuesOfFacetFields(eventsFilterEntity *entities.EventsFilterEntity, facetFields []string, limit int) ([]map[string]any, error) {
    selectedColumns := []string{}
    facetSelects := []string{}
    facetParams := []any{}
    for facetIndex, facetField := range facetFields {
        columns, isKnownField := columnsByFacetField[facetField]
        if !isKnownField {
            continue
        }
        valueAlias := fmt.Sprintf("facet_value_%d", facetIndex)
        filterAlias := fmt.Sprintf("filter_value_%d", facetIndex)
        selectedColumns = append(selectedColumns, fmt.Sprintf("%s AS %s, %s AS %s", columns[0], valueAlias, columns[1], filterAlias))
        facetSelects = append(facetSelects, fmt.Sprintf(`SELECT * FROM (
            SELECT ? AS facet_field, %s AS facet_value, %s AS filter_value, COUNT(*) AS n_events
            FROM filtered_events
            GROUP BY %s, %s
            ORDER BY n_events DESC, facet_value ASC
            LIMIT %d
        )`, valueAlias, filterAlias, valueAlias, filterAlias, limit))
        facetParams = append(facetParams, facetField)
    }
    if len(facetSelects) == 0 {
        return []map[string]any{}, nil
    }
    conditionsSql, params := r.getFilterSqlAndParams(eventsFilterEntity)
    sql := fmt.Sprintf(`
        -- getTopValuesOfFacetFields
        WITH filtered_events AS MATERIALIZED (
            SELECT %s
            %s
            WHERE 1=1
            %s
        )
        %s
        `, strings.Join(selectedColumns, ", "), eventsFromSql, conditionsSql, strings.Join(facetSelects, "\n        UNION ALL\n        "))
    return r.Query(sql, append(params, facetParams...)...)
}

// getFilterSqlAndParams las condiciones (AND ...) de un filtro y sus parametros, en el mismo orden. Todos los valores
// que vienen de la peticion van como parametro (?).
func (r *EventsReaderSqliteRepository) getFilterSqlAndParams(eventsFilterEntity *entities.EventsFilterEntity) (string, []any) {
    conditions := []string{}
    params := []any{}
    if from := eventsFilterEntity.GetFrom(); from != "" {
        conditions = append(conditions, "AND e.occurred_at >= ?")
        params = append(params, from)
    }
    if to := eventsFilterEntity.GetTo(); to != "" {
        conditions = append(conditions, "AND e.occurred_at <= ?")
        params = append(params, to)
    }
    for _, field := range enums.EventsFilterFieldEnum.VALUES {
        column := columnsByFilterField[field]
        if includedValues := eventsFilterEntity.GetIncludedValues(field); len(includedValues) > 0 {
            conditions = append(conditions, fmt.Sprintf("AND %s IN (%s)", column, r.getPlaceholders(len(includedValues))))
            params = append(params, r.getParams(includedValues)...)
        }
        if excludedValues := eventsFilterEntity.GetExcludedValues(field); len(excludedValues) > 0 && nullableFilterColumns[column] {
            conditions = append(conditions, fmt.Sprintf("AND (%s IS NULL OR %s NOT IN (%s))", column, column, r.getPlaceholders(len(excludedValues))))
            params = append(params, r.getParams(excludedValues)...)
        } else if len(excludedValues) > 0 {
            conditions = append(conditions, fmt.Sprintf("AND %s NOT IN (%s)", column, r.getPlaceholders(len(excludedValues))))
            params = append(params, r.getParams(excludedValues)...)
        }
    }
    if search := eventsFilterEntity.GetSearch(); search != "" {
        conditions = append(conditions, `AND e.message LIKE ? ESCAPE '\'`)
        params = append(params, "%"+r.getLikeEscaped(search)+"%")
    }
    return strings.Join(conditions, "\n        "), params
}

func (r *EventsReaderSqliteRepository) getPlaceholders(count int) string {
    return strings.TrimSuffix(strings.Repeat("?, ", count), ", ")
}

func (r *EventsReaderSqliteRepository) getParams(values []string) []any {
    params := make([]any, 0, len(values))
    for _, value := range values {
        params = append(params, value)
    }
    return params
}

// getAttributesOrNil la columna guarda JSON: la API lo devuelve como objeto, no como texto. NULL o "" = sin
// attributes (nil); un texto que no es un objeto JSON es una fila corrupta y se propaga el error.
func (r *EventsReaderSqliteRepository) getAttributesOrNil(rawAttributes any) (map[string]any, error) {
    var attributesJson string
    switch typedValue := rawAttributes.(type) {
    case string:
        attributesJson = typedValue
    case []byte:
        attributesJson = string(typedValue)
    default:
        return nil, nil
    }
    if strings.TrimSpace(attributesJson) == "" {
        return nil, nil
    }
    attributes := map[string]any{}
    if err := json.Unmarshal([]byte(attributesJson), &attributes); err != nil {
        return nil, err
    }
    return attributes, nil
}

// getLikeEscaped % y _ del texto buscado son literales, no comodines.
func (r *EventsReaderSqliteRepository) getLikeEscaped(text string) string {
    return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text)
}
