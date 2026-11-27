package services

import "siem-client/src/modules/infraversions/domain/entities"

// ExposedComponentsCounter cuantas piezas del inventario se ven desde fuera de la maquina (is_exposed).
type ExposedComponentsCounter struct{}

func ExposedComponentsCounterGetInstance() *ExposedComponentsCounter {
    return &ExposedComponentsCounter{}
}

// GetExposedComponentsCount sobre el inventario guardado (los primitivos de InfraComponentEntity por clave).
func (c *ExposedComponentsCounter) GetExposedComponentsCount(components map[string]any) int {
    exposedComponentsCount := 0
    for _, rawPrimitives := range components {
        primitives, isMap := rawPrimitives.(map[string]any)
        if isMap && entities.InfraComponentEntityFromPrimitives(primitives).IsExposed() {
            exposedComponentsCount++
        }
    }
    return exposedComponentsCount
}
