package traits

import (
    "siem-backend/src/core/config"

    sharedenums "siem-backend/src/modules/shared/domain/enums"
    sharedtraits "siem-backend/src/modules/shared/infrastructure/traits"
    sharedexceptions "siem-backend/src/modules/shared/infrastructure/exceptions"

    agentsrepositories "siem-backend/src/modules/agents/infrastructure/repositories"

    "siem-backend/src/modules/monitors/domain/enums"
    "siem-backend/src/modules/monitors/domain/services"
    "siem-backend/src/modules/monitors/application/monitorinput"
    "siem-backend/src/modules/monitors/infrastructure/repositories"
    "siem-backend/src/modules/monitors/domain/exceptions"
)

// MonitorSaverTrait las comprobaciones que comparten el alta y la edicion de un monitor: campos validos, agente del
// proyecto y nombre libre. Se embebe en CreateMonitorService y UpdateMonitorService.
type MonitorSaverTrait struct {
    sharedtraits.ErrorStackTrait

    agentsReaderSqliteRepository   *agentsrepositories.AgentsReaderSqliteRepository
    MonitorsReaderSqliteRepository *repositories.MonitorsReaderSqliteRepository
    MonitorsWriterSqliteRepository *repositories.MonitorsWriterSqliteRepository
    MonitorFieldsValidator         *services.MonitorFieldsValidator
    monitorCollisionFinder         *services.MonitorCollisionFinder
}

func NewMonitorSaverTrait() MonitorSaverTrait {
    return MonitorSaverTrait{
        agentsReaderSqliteRepository:   agentsrepositories.AgentsReaderSqliteRepositoryGetInstance(),
        MonitorsReaderSqliteRepository: repositories.MonitorsReaderSqliteRepositoryGetInstance(),
        MonitorsWriterSqliteRepository: repositories.MonitorsWriterSqliteRepositoryGetInstance(),
        MonitorFieldsValidator:         services.MonitorFieldsValidatorGetInstance(),
        monitorCollisionFinder:         services.MonitorCollisionFinderGetInstance(),
    }
}

// FailIfWrongInput *FieldsException (400) con el detalle por campo. monitorType: el del alta o, al editar, el que ya
// tiene el monitor (no cambia).
func (t MonitorSaverTrait) FailIfWrongInput(monitorInput monitorinput.MonitorInput, monitorType string) error {
    errors := t.MonitorFieldsValidator.GetErrors(
        monitorInput.GetMonitorName(), monitorType, t.GetIntervalSeconds(monitorInput, monitorType), monitorInput.GetMonitorConfig(),
        monitorInput.GetWarningThreshold(), monitorInput.GetCriticalThreshold(),
    )
    if len(errors) == 0 {
        return nil
    }
    return sharedexceptions.FieldsExceptionBadRequestCustom(
        t.GetErrorStackMessage(config.Tr(sharedenums.SharedMessageEnum.FIELDS_VALIDATION_ERRORS), errors),
    )
}

// GetIntervalSeconds el que llega o, sin interval_seconds, el de su tipo. monitorType: el del alta o, al editar, el
// que ya tiene el monitor.
func (t MonitorSaverTrait) GetIntervalSeconds(monitorInput monitorinput.MonitorInput, monitorType string) int {
    if monitorInput.HasIntervalSeconds() {
        return monitorInput.GetIntervalSeconds()
    }
    return t.MonitorFieldsValidator.GetDefaultIntervalSeconds(monitorType)
}

// TryToGetAgentIdOrFail 0 si el monitor es de todos los agentes (agent_uuid vacio); *FieldsException (400) si el agente no
// existe o es de otro proyecto.
func (t MonitorSaverTrait) TryToGetAgentIdOrFail(agentUuid string, projectId int) (int, error) {
    if agentUuid == "" {
        return 0, nil
    }
    agentEntity, err := t.agentsReaderSqliteRepository.GetAgentByAgentUuid(agentUuid)
    if err != nil {
        return 0, err
    }
    if agentEntity == nil || agentEntity.GetProjectId() != projectId {
        return 0, sharedexceptions.FieldsExceptionBadRequestCustom(
            config.Tr(enums.MonitorsMessageEnum.AGENT_X_NOT_FOUND_IN_PROJECT, agentUuid),
        )
    }
    return agentEntity.GetId(), nil
}

// FailIfMonitorNameExists *MonitorsException (409). excludedMonitorId: el propio monitor al editar (0 en el alta).
func (t MonitorSaverTrait) FailIfMonitorNameExists(projectId int, monitorName string, excludedMonitorId int) error {
    doesMonitorNameExist, err := t.MonitorsReaderSqliteRepository.DoesMonitorNameExistInProject(projectId, monitorName, excludedMonitorId)
    if err != nil {
        return err
    }
    if doesMonitorNameExist {
        return exceptions.ConflictCustom(config.Tr(enums.MonitorsMessageEnum.MONITOR_NAME_X_ALREADY_EXISTS, monitorName))
    }
    return nil
}

// FailIfMonitorResourceExists *MonitorsException (409) si otro monitor ya vigila el mismo recurso en un agente que
// tambien aplicaria este (la regla es de MonitorCollisionFinder). excludedMonitorId: el propio monitor al editar (0 en
// el alta).
func (t MonitorSaverTrait) FailIfMonitorResourceExists(projectId int, agentId int, monitorType string, normalizedConfig map[string]any, excludedMonitorId int) error {
    monitorEntities, err := t.MonitorsReaderSqliteRepository.GetMonitorsByProjectId(projectId)
    if err != nil {
        return err
    }
    collidingMonitorEntity := t.monitorCollisionFinder.GetCollidingMonitorEntityOrNil(
        monitorEntities, agentId, monitorType, normalizedConfig, excludedMonitorId,
    )
    if collidingMonitorEntity == nil {
        return nil
    }
    scopeName := collidingMonitorEntity.GetAgentName()
    if collidingMonitorEntity.GetAgentId() == 0 {
        scopeName = enums.MonitorsMessageEnum.ALL_AGENTS
    }
    return exceptions.ConflictCustom(config.Tr(
        enums.MonitorsMessageEnum.MONITOR_X_ALREADY_WATCHES_IT, collidingMonitorEntity.GetMonitorName(), monitorType, scopeName,
    ))
}
