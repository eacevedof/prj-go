package services

import (
    "slices"

    "siem-client/src/modules/infraversions/domain/enums"
    "siem-client/src/modules/infraversions/domain/entities"
)

// InfraComponentChangesDetector compara el inventario de ahora con el de la pasada anterior (state/infra-versions.json)
// y devuelve los cambios y el inventario a guardar.
//   - sin inventario anterior (nil): todo sale como detected con is_initial.
//   - nuevo -> detected · otra version, o cambia si se ve desde fuera -> changed · ya no esta -> removed.
//   - igual -> nada (GetChangesAndNextComponents), o present en el reenvio entero
//     (GetFullRefreshChangesAndNextComponents).
//
// Una version que ahora no se ha podido leer (el --version ha tardado o fallado) no pisa la conocida: se mantiene la
// anterior, asi un fallo puntual no sale como un cambio de version.
type InfraComponentChangesDetector struct{}

func InfraComponentChangesDetectorGetInstance() *InfraComponentChangesDetector {
    return &InfraComponentChangesDetector{}
}

// GetChangesAndNextComponents solo lo que cambia: detected, changed y removed.
func (d *InfraComponentChangesDetector) GetChangesAndNextComponents(previousComponents map[string]any, componentEntities []*entities.InfraComponentEntity) ([]*entities.InfraComponentChangeEntity, map[string]any) {
    isInitial := previousComponents == nil
    changeEntities := []*entities.InfraComponentChangeEntity{}
    nextComponents := map[string]any{}

    for _, componentEntity := range componentEntities {
        componentKey := componentEntity.GetKey()
        if _, isRepeated := nextComponents[componentKey]; isRepeated {
            continue
        }
        previousPrimitives, wasThere := previousComponents[componentKey].(map[string]any)
        if !wasThere {
            changeEntities = append(changeEntities, d.getChangeEntity(enums.InfraComponentActionEnum.DETECTED, componentEntity, "", false, isInitial))
            nextComponents[componentKey] = componentEntity.ToPrimitives()
            continue
        }

        previousEntity := entities.InfraComponentEntityFromPrimitives(previousPrimitives)
        if componentEntity.GetVersion() == "" && previousEntity.GetVersion() != "" {
            componentEntity = componentEntity.GetCopyWithVersion(previousEntity.GetVersion(), previousEntity.GetVersionSource())
        }
        nextComponents[componentKey] = componentEntity.ToPrimitives()
        if componentEntity.GetVersion() != previousEntity.GetVersion() || componentEntity.IsExposed() != previousEntity.IsExposed() {
            changeEntities = append(changeEntities, d.getChangeEntity(
                enums.InfraComponentActionEnum.CHANGED, componentEntity, previousEntity.GetVersion(), previousEntity.IsExposed(), false,
            ))
        }
    }

    for _, removedKey := range d.getSortedKeysNotIn(previousComponents, nextComponents) {
        previousPrimitives, _ := previousComponents[removedKey].(map[string]any)
        previousEntity := entities.InfraComponentEntityFromPrimitives(previousPrimitives)
        changeEntities = append(changeEntities, d.getChangeEntity(
            enums.InfraComponentActionEnum.REMOVED, previousEntity, previousEntity.GetVersion(), previousEntity.IsExposed(), false,
        ))
    }
    return changeEntities, nextComponents
}

// GetFullRefreshChangesAndNextComponents los cambios de GetChangesAndNextComponents y, ademas, cada componente que
// sigue igual como present (ordenados por clave): el reenvio entero de cada FULL_REFRESH_SECONDS.
func (d *InfraComponentChangesDetector) GetFullRefreshChangesAndNextComponents(previousComponents map[string]any, componentEntities []*entities.InfraComponentEntity) ([]*entities.InfraComponentChangeEntity, map[string]any) {
    changeEntities, nextComponents := d.GetChangesAndNextComponents(previousComponents, componentEntities)
    changedKeys := map[string]any{}
    for _, changeEntity := range changeEntities {
        changedKeys[changeEntity.GetInfraComponentEntity().GetKey()] = true
    }
    for _, presentKey := range d.getSortedKeysNotIn(nextComponents, changedKeys) {
        if _, wasThere := previousComponents[presentKey]; !wasThere {
            continue
        }
        componentEntity := entities.InfraComponentEntityFromPrimitives(nextComponents[presentKey].(map[string]any))
        changeEntities = append(changeEntities, d.getChangeEntity(
            enums.InfraComponentActionEnum.PRESENT, componentEntity, "", componentEntity.IsExposed(), false,
        ))
    }
    return changeEntities, nextComponents
}

func (d *InfraComponentChangesDetector) getChangeEntity(action string, componentEntity *entities.InfraComponentEntity, previousVersion string, wasExposed bool, isInitial bool) *entities.InfraComponentChangeEntity {
    return entities.InfraComponentChangeEntityFromPrimitives(map[string]any{
        enums.InfraComponentAttributeEnum.ACTION:              action,
        enums.InfraComponentChangeKeyEnum.COMPONENT:           componentEntity.ToPrimitives(),
        enums.InfraComponentAttributeEnum.PREVIOUS_VERSION:    previousVersion,
        enums.InfraComponentAttributeEnum.PREVIOUS_IS_EXPOSED: wasExposed,
        enums.InfraComponentAttributeEnum.IS_INITIAL:          isInitial,
    })
}

// getSortedKeysNotIn las claves de sourceComponents que no estan en excludedComponents, ordenadas.
func (d *InfraComponentChangesDetector) getSortedKeysNotIn(sourceComponents map[string]any, excludedComponents map[string]any) []string {
    keys := []string{}
    for key := range sourceComponents {
        if _, isExcluded := excludedComponents[key]; !isExcluded {
            keys = append(keys, key)
        }
    }
    slices.Sort(keys)
    return keys
}
