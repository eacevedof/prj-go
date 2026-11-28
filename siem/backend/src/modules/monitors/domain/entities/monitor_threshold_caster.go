package entities

import (
    "encoding/json"
)

// MonitorThresholdCaster el valor de un umbral de monitor, venga de una fila de BD, del JSON de la API o de un servicio.
// Lo usan MonitorEntity y MonitorInput (el dto de alta y edicion).
type MonitorThresholdCaster struct{}

func MonitorThresholdCasterGetInstance() *MonitorThresholdCaster {
    return &MonitorThresholdCaster{}
}

// GetFloatOrNil un umbral: numero (JSON o BD) -> su valor; nil, "" o algo que no es un numero -> nil (sin umbral).
func (c *MonitorThresholdCaster) GetFloatOrNil(rawValue any) *float64 {
    var value float64
    switch typedValue := rawValue.(type) {
    case *float64:
        return typedValue
    case float64:
        value = typedValue
    case int:
        value = float64(typedValue)
    case int64:
        value = float64(typedValue)
    case json.Number:
        parsedValue, err := typedValue.Float64()
        if err != nil {
            return nil
        }
        value = parsedValue
    default:
        return nil
    }
    return &value
}
