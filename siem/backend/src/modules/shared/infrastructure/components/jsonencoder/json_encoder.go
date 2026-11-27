package jsonencoder

import (
    "bytes"
    "encoding/json"
    "strings"
)

// JsonEncoder lo que se guarda en una columna JSON (aliases, references, affected, ports): compacto y sin escapar
// & < > (las urls y los puertos "->" van tal cual). Un fallo al codificar vuelve tal cual: el writer no escribe nada.
type JsonEncoder struct{}

func GetInstance() *JsonEncoder {
    return &JsonEncoder{}
}

func (e *JsonEncoder) GetJsonOrFail(value any) (string, error) {
    var buffer bytes.Buffer
    encoder := json.NewEncoder(&buffer)
    encoder.SetEscapeHTML(false)
    if err := encoder.Encode(value); err != nil {
        return "", err
    }
    return strings.TrimSpace(buffer.String()), nil
}
