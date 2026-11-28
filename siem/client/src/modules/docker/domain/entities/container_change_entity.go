package entities

import "strings"

// ContainerChangeEntity lo que le ha pasado a un contenedor desde la pasada anterior: su estado actual, el tipo de
// cambio (ContainerChangeKindEnum) y como estaba antes.
type ContainerChangeEntity struct {
    containerEntity *ContainerEntity
    changeKind      string
    previousStatus  string
    previousHealth  string
}

func ContainerChangeEntityFromPrimitives(containerEntity *ContainerEntity, changeKind string, previousStatus string, previousHealth string) *ContainerChangeEntity {
    return &ContainerChangeEntity{
        containerEntity: containerEntity,
        changeKind:      strings.TrimSpace(changeKind),
        previousStatus:  strings.TrimSpace(previousStatus),
        previousHealth:  strings.TrimSpace(previousHealth),
    }
}

func (e *ContainerChangeEntity) GetContainerEntity() *ContainerEntity {
    return e.containerEntity
}

func (e *ContainerChangeEntity) GetChangeKind() string {
    return e.changeKind
}

func (e *ContainerChangeEntity) GetPreviousStatus() string {
    return e.previousStatus
}

func (e *ContainerChangeEntity) GetPreviousHealth() string {
    return e.previousHealth
}
