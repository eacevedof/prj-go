package services

import (
    "slices"
    "strings"

    "siem-client/src/modules/infraversions/domain/entities"
)

// PreviousInfraComponentsSelector de las piezas de la pasada anterior (state/infra-versions.json), las que hay que dar
// por iguales en esta porque ahora no se han podido leer: asi un fallo puntual no sale como una baja (removed) y, cuando
// se vuelve a poder, como un alta (detected).
type PreviousInfraComponentsSelector struct{}

func PreviousInfraComponentsSelectorGetInstance() *PreviousInfraComponentsSelector {
    return &PreviousInfraComponentsSelector{}
}

// GetDockerManagedEntities Docker no responde: todas las que dependen de el (contenedores y motor).
func (s *PreviousInfraComponentsSelector) GetDockerManagedEntities(previousComponents map[string]any) []*entities.InfraComponentEntity {
    componentEntities := []*entities.InfraComponentEntity{}
    for _, componentEntity := range s.getPreviousEntities(previousComponents) {
        if componentEntity.IsDockerManaged() {
            componentEntities = append(componentEntities, componentEntity)
        }
    }
    return componentEntities
}

// GetUnreadEntities las de un contenedor que no se ha podido inspeccionar (por su nombre) y las nativas de un proceso
// cuyo cgroup no se ha podido leer (por su ejecutable), salvo las que ya estan en el inventario de ahora (mismo
// GetKey: p. ej. otro proceso del mismo programa si se ha podido leer).
func (s *PreviousInfraComponentsSelector) GetUnreadEntities(
    previousComponents map[string]any,
    currentEntities []*entities.InfraComponentEntity,
    unreadContainerNames []string,
    unreadNativeExes []string,
) []*entities.InfraComponentEntity {
    currentKeys := []string{}
    for _, currentEntity := range currentEntities {
        currentKeys = append(currentKeys, currentEntity.GetKey())
    }
    componentEntities := []*entities.InfraComponentEntity{}
    for _, componentEntity := range s.getPreviousEntities(previousComponents) {
        if slices.Contains(currentKeys, componentEntity.GetKey()) {
            continue
        }
        isUnreadContainer := componentEntity.IsDocker() && slices.Contains(unreadContainerNames, componentEntity.GetName())
        isUnreadNative := componentEntity.IsNative() && componentEntity.GetExe() != "" && slices.Contains(unreadNativeExes, componentEntity.GetExe())
        if isUnreadContainer || isUnreadNative {
            componentEntities = append(componentEntities, componentEntity)
        }
    }
    return componentEntities
}

// getPreviousEntities ordenadas por GetKey: el orden del mapa no baila entre pasadas.
func (s *PreviousInfraComponentsSelector) getPreviousEntities(previousComponents map[string]any) []*entities.InfraComponentEntity {
    componentEntities := []*entities.InfraComponentEntity{}
    for _, rawPrimitives := range previousComponents {
        primitives, isMap := rawPrimitives.(map[string]any)
        if !isMap {
            continue
        }
        componentEntities = append(componentEntities, entities.InfraComponentEntityFromPrimitives(primitives))
    }
    slices.SortFunc(componentEntities, func(left *entities.InfraComponentEntity, right *entities.InfraComponentEntity) int {
        return strings.Compare(left.GetKey(), right.GetKey())
    })
    return componentEntities
}
