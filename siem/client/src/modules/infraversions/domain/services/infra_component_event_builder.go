package services

import (
    "maps"
    "strings"
    "time"

    sharedenums "siem-client/src/modules/shared/domain/enums"
    sharedservices "siem-client/src/modules/shared/domain/services"

    agentconfigentities "siem-client/src/modules/agentconfig/domain/entities"

    collectorsenums "siem-client/src/modules/collectors/domain/enums"

    "siem-client/src/modules/infraversions/domain/enums"
    "siem-client/src/modules/infraversions/domain/entities"
)

// InfraComponentEventBuilder monta el evento infra_component con el contrato del backend. source_name = el producto
// (las facetas del visor dicen "que hay": nginx, mariadb...); attributes = los primitivos del componente + accion +
// monitor (+ version y exposicion de antes si cambian). La gravedad no se manda: la decide el backend (lo expuesto que
// aparece, cambia o se va, info; el resto, debug). Formato del mensaje: InfraFormatEnum.
type InfraComponentEventBuilder struct{}

func InfraComponentEventBuilderGetInstance() *InfraComponentEventBuilder {
    return &InfraComponentEventBuilder{}
}

func (b *InfraComponentEventBuilder) GetChangeEvent(remoteMonitorEntity *agentconfigentities.RemoteMonitorEntity, changeEntity *entities.InfraComponentChangeEntity, occurredAt time.Time) map[string]any {
    componentEntity := changeEntity.GetInfraComponentEntity()
    attributes := b.getBaseAttributes(remoteMonitorEntity)
    maps.Copy(attributes, componentEntity.ToPrimitives())
    attributes[enums.InfraComponentAttributeEnum.ACTION] = changeEntity.GetAction()
    if changeEntity.IsChanged() {
        attributes[enums.InfraComponentAttributeEnum.PREVIOUS_VERSION] = changeEntity.GetPreviousVersion()
        attributes[enums.InfraComponentAttributeEnum.PREVIOUS_IS_EXPOSED] = changeEntity.WasExposed()
    }
    if changeEntity.IsInitial() {
        attributes[enums.InfraComponentAttributeEnum.IS_INITIAL] = true
    }
    return b.getEvent(componentEntity.GetProduct(), b.getMessage(changeEntity), attributes, occurredAt)
}

// GetUnavailableEvent en este sistema no se puede hacer el inventario (no es Linux): con is_unavailable y el motivo en
// el mensaje. source_name = el monitor. Quien lo llama lo manda una sola vez.
func (b *InfraComponentEventBuilder) GetUnavailableEvent(remoteMonitorEntity *agentconfigentities.RemoteMonitorEntity, reason string, occurredAt time.Time) map[string]any {
    attributes := b.getBaseAttributes(remoteMonitorEntity)
    attributes[enums.InfraComponentAttributeEnum.IS_UNAVAILABLE] = true
    return b.getEvent(
        remoteMonitorEntity.GetMonitorName(),
        sharedservices.Tr(enums.InfraFormatEnum.X_NOT_AVAILABLE_X, remoteMonitorEntity.GetMonitorType(), reason),
        attributes,
        occurredAt,
    )
}

// getMessage "changed nginx 1.27.1 -> 1.27.2 · docker cont-nginx (nginx:1.27) · exposed 0.0.0.0:80->80/tcp".
func (b *InfraComponentEventBuilder) getMessage(changeEntity *entities.InfraComponentChangeEntity) string {
    componentEntity := changeEntity.GetInfraComponentEntity()
    version := b.getVersionLabel(componentEntity.GetVersion())

    messageParts := []string{}
    if changeEntity.IsChanged() && changeEntity.GetPreviousVersion() != componentEntity.GetVersion() {
        messageParts = append(messageParts, sharedservices.Tr(enums.InfraFormatEnum.PRODUCT_VERSION_CHANGE,
            changeEntity.GetAction(), componentEntity.GetProduct(), b.getVersionLabel(changeEntity.GetPreviousVersion()), version))
    } else {
        messageParts = append(messageParts, sharedservices.Tr(enums.InfraFormatEnum.PRODUCT_VERSION, changeEntity.GetAction(), componentEntity.GetProduct(), version))
    }

    detail := componentEntity.GetImage()
    if detail == "" {
        detail = componentEntity.GetExe()
    }
    if detail == "" {
        messageParts = append(messageParts, sharedservices.Tr(enums.InfraFormatEnum.ORIGIN_NAME, componentEntity.GetOrigin(), componentEntity.GetName()))
    } else {
        messageParts = append(messageParts, sharedservices.Tr(enums.InfraFormatEnum.ORIGIN_NAME_DETAIL, componentEntity.GetOrigin(), componentEntity.GetName(), detail))
    }

    if componentEntity.IsExposed() {
        messageParts = append(messageParts, sharedservices.Tr(enums.InfraFormatEnum.EXPOSED_X, strings.Join(componentEntity.GetPorts(), enums.InfraFormatEnum.PORTS_SEPARATOR)))
    } else if componentEntity.GetOrigin() != enums.InfraComponentOriginEnum.SYSTEM {
        messageParts = append(messageParts, enums.InfraFormatEnum.INTERNAL)
    }
    if changeEntity.IsInitial() {
        messageParts = append(messageParts, enums.InfraFormatEnum.ALREADY_THERE)
    }
    return strings.Join(messageParts, enums.InfraFormatEnum.MESSAGE_PART_SEPARATOR)
}

func (b *InfraComponentEventBuilder) getVersionLabel(version string) string {
    if version == "" {
        return enums.InfraFormatEnum.UNKNOWN_VERSION
    }
    return version
}

func (b *InfraComponentEventBuilder) getBaseAttributes(remoteMonitorEntity *agentconfigentities.RemoteMonitorEntity) map[string]any {
    return map[string]any{
        enums.InfraComponentAttributeEnum.MONITOR_UUID: remoteMonitorEntity.GetMonitorUuid(),
        enums.InfraComponentAttributeEnum.MONITOR_TYPE: remoteMonitorEntity.GetMonitorType(),
    }
}

func (b *InfraComponentEventBuilder) getEvent(sourceName string, message string, attributes map[string]any, occurredAt time.Time) map[string]any {
    return map[string]any{
        collectorsenums.CollectorsKeyEnum.EVENT_TYPE:  enums.INFRA_COMPONENT_EVENT_TYPE,
        collectorsenums.CollectorsKeyEnum.SOURCE_NAME: sourceName,
        collectorsenums.CollectorsKeyEnum.MESSAGE:     message,
        collectorsenums.CollectorsKeyEnum.OCCURRED_AT: occurredAt.UTC().Format(sharedenums.DateTimeFormatEnum.EVENT_DATE_TIME),
        collectorsenums.CollectorsKeyEnum.ATTRIBUTES:  attributes,
    }
}
