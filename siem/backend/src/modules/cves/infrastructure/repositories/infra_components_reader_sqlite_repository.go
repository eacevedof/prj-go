package repositories

import (
    sharedrepositories "siem-backend/src/modules/shared/infrastructure/repositories"
)

// InfraComponentsReaderSqliteRepository lecturas del inventario actual (app_infra_components) con su agente y proyecto.
type InfraComponentsReaderSqliteRepository struct {
    sharedrepositories.AbstractSqliteRepository
}

func InfraComponentsReaderSqliteRepositoryGetInstance() *InfraComponentsReaderSqliteRepository {
    return &InfraComponentsReaderSqliteRepository{AbstractSqliteRepository: sharedrepositories.NewAbstractSqliteRepository()}
}

// GetDistinctProductVersions los pares producto+version distintos con version conocida: lo que hay que consultar.
func (r *InfraComponentsReaderSqliteRepository) GetDistinctProductVersions() ([]map[string]any, error) {
    sql := `
        -- getDistinctProductVersions
        SELECT DISTINCT
            product, version
        FROM ` + "`app_infra_components`" + `
        WHERE 1=1
        AND version <> ''
        ORDER BY product, version
        `
    return r.Query(sql)
}

// GetComponentRows todo el inventario con el uuid y nombre de su proyecto y agente y el host del agente.
func (r *InfraComponentsReaderSqliteRepository) GetComponentRows() ([]map[string]any, error) {
    return r.Query(r.getComponentsSelect() + `
        ORDER BY p.project_name, a.agent_name, c.product, c.name
        `)
}

// GetComponentRowsByProductVersion las piezas con ese producto y version (los afectados por una vulnerabilidad).
func (r *InfraComponentsReaderSqliteRepository) GetComponentRowsByProductVersion(product string, version string) ([]map[string]any, error) {
    return r.Query(r.getComponentsSelect()+`
        AND c.product = ?
        AND c.version = ?
        ORDER BY p.project_name, a.agent_name, c.name
        `, product, version)
}

func (r *InfraComponentsReaderSqliteRepository) getComponentsSelect() string {
    return `
        -- getComponents
        SELECT
            c.origin, c.product, c.version, c.name, c.image, c.is_exposed,
            p.project_uuid, p.project_name, a.agent_uuid, a.agent_name, COALESCE(a.host_name, '') AS host_name
        FROM ` + "`app_infra_components`" + ` c
        INNER JOIN ` + "`app_agents`" + ` a ON a.id = c.agent_id
        INNER JOIN ` + "`app_projects`" + ` p ON p.id = c.project_id
        WHERE 1=1
        `
}
