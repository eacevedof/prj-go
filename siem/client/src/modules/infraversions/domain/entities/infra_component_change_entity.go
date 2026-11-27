package entities

import (
    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/infraversions/domain/enums"
)

// InfraComponentChangeEntity lo que le ha pasado a un componente entre dos pasadas (InfraComponentActionEnum), con la
// version y la exposicion de antes cuando cambian. isInitial = primera pasada del monitor: todo sale como detected.
type InfraComponentChangeEntity struct {
    action               string
    infraComponentEntity *InfraComponentEntity
    previousVersion      string
    wasExposed           bool
    isInitial            bool
}

// InfraComponentChangeEntityFromPrimitives action, previous_version, previous_is_exposed e is_initial
// (InfraComponentAttributeEnum) y component (InfraComponentChangeKeyEnum: los primitivos del componente).
func InfraComponentChangeEntityFromPrimitives(primitives map[string]any) *InfraComponentChangeEntity {
    componentPrimitives, _ := primitives[enums.InfraComponentChangeKeyEnum.COMPONENT].(map[string]any)
    if componentPrimitives == nil {
        componentPrimitives = map[string]any{}
    }
    wasExposed, _ := primitives[enums.InfraComponentAttributeEnum.PREVIOUS_IS_EXPOSED].(bool)
    isInitial, _ := primitives[enums.InfraComponentAttributeEnum.IS_INITIAL].(bool)
    return &InfraComponentChangeEntity{
        action:               sharedservices.GetTrimmedString(primitives, enums.InfraComponentAttributeEnum.ACTION),
        infraComponentEntity: InfraComponentEntityFromPrimitives(componentPrimitives),
        previousVersion:      sharedservices.GetTrimmedString(primitives, enums.InfraComponentAttributeEnum.PREVIOUS_VERSION),
        wasExposed:           wasExposed,
        isInitial:            isInitial,
    }
}

func (e *InfraComponentChangeEntity) GetAction() string {
    return e.action
}

func (e *InfraComponentChangeEntity) GetInfraComponentEntity() *InfraComponentEntity {
    return e.infraComponentEntity
}

func (e *InfraComponentChangeEntity) GetPreviousVersion() string {
    return e.previousVersion
}

func (e *InfraComponentChangeEntity) WasExposed() bool {
    return e.wasExposed
}

func (e *InfraComponentChangeEntity) IsInitial() bool {
    return e.isInitial
}

func (e *InfraComponentChangeEntity) IsChanged() bool {
    return e.action == enums.InfraComponentActionEnum.CHANGED
}
