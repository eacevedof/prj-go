package repositories

import (
    "fmt"

    "siem-backend/src/modules/shared/infrastructure/components/jsonencoder"
    sharedrepositories "siem-backend/src/modules/shared/infrastructure/repositories"

    "siem-backend/src/modules/cves/domain/entities"
)

// InfraComponentsWriterSqliteRepository app_infra_components: el inventario actual de cada agente. Lo escribe el
// worker de la cola (dentro de la transaccion del lote: por eso es un repositorio que se une a RunInSharedTransaction).
type InfraComponentsWriterSqliteRepository struct {
    sharedrepositories.AbstractSqliteRepository
    jsonEncoder *jsonencoder.JsonEncoder
}

func InfraComponentsWriterSqliteRepositoryGetInstance() *InfraComponentsWriterSqliteRepository {
    return &InfraComponentsWriterSqliteRepository{
        AbstractSqliteRepository: sharedrepositories.NewAbstractSqliteRepository(),
        jsonEncoder:              jsonencoder.GetInstance(),
    }
}

// UpsertComponent detected / changed / present: la pieza queda con lo ultimo que dijo el agente; first_seen_at no se
// toca si ya estaba. Los puertos van como lista JSON (columna ports): si no se pueden codificar, vuelve el error sin
// escribir.
func (r *InfraComponentsWriterSqliteRepository) UpsertComponent(infraComponentEntity *entities.InfraComponentEntity) (int, error) {
    portsJson, err := r.jsonEncoder.GetJsonOrFail(infraComponentEntity.GetPorts())
    if err != nil {
        return 0, err
    }
    isExposed := 0
    if infraComponentEntity.IsExposed() {
        isExposed = 1
    }
    sql := fmt.Sprintf(`
        -- upsertComponent
        INSERT INTO `+"`app_infra_components`"+`
            (project_id, agent_id, component_key, origin, product, version, version_source, name, image, exe, is_exposed,
            ports, first_seen_at, last_seen_at)
        VALUES
            (%d, %d, ?, ?, ?, ?, ?, ?, ?, ?, %d, ?, ?, ?)
        ON CONFLICT (agent_id, component_key) DO UPDATE SET
            project_id = excluded.project_id, origin = excluded.origin, product = excluded.product,
            version = excluded.version, version_source = excluded.version_source, name = excluded.name,
            image = excluded.image, exe = excluded.exe, is_exposed = excluded.is_exposed, ports = excluded.ports,
            last_seen_at = excluded.last_seen_at
        `, infraComponentEntity.GetProjectId(), infraComponentEntity.GetAgentId(), isExposed)
    return r.Execute(sql,
        infraComponentEntity.GetComponentKey(),
        infraComponentEntity.GetOrigin(),
        infraComponentEntity.GetProduct(),
        infraComponentEntity.GetVersion(),
        infraComponentEntity.GetVersionSource(),
        infraComponentEntity.GetName(),
        infraComponentEntity.GetImage(),
        infraComponentEntity.GetExe(),
        portsJson,
        infraComponentEntity.GetSeenAt(),
        infraComponentEntity.GetSeenAt(),
    )
}

// DeleteComponent removed: la pieza ya no esta en ese agente.
func (r *InfraComponentsWriterSqliteRepository) DeleteComponent(agentId int, componentKey string) (int, error) {
    sql := fmt.Sprintf(`
        -- deleteComponent
        DELETE FROM `+"`app_infra_components`"+`
        WHERE 1=1
        AND agent_id = %d
        AND component_key = ?
        `, agentId)
    return r.Execute(sql, componentKey)
}

// DeleteComponentsNotSeenSince lo que el agente no ha confirmado desde lastSeenBefore (manda present cada 24 h): el
// agente se ha parado o le han quitado el monitor infra_versions.
func (r *InfraComponentsWriterSqliteRepository) DeleteComponentsNotSeenSince(lastSeenBefore string) (int, error) {
    sql := `
        -- deleteComponentsNotSeenSince
        DELETE FROM ` + "`app_infra_components`" + `
        WHERE 1=1
        AND last_seen_at < ?
        `
    return r.Execute(sql, lastSeenBefore)
}
