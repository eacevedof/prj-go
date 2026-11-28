package repositories

import (
    "bytes"
    "encoding/json"
    "errors"
    "io/fs"
    "os"

    "siem-client/src/modules/agentconfig/domain/entities"
)

// AgentConfigReaderJsonRepository lee siem-client.json. Las claves desconocidas son un error (una errata como
// "intervalo_seconds" no puede quedar en silencio con el valor por defecto).
type AgentConfigReaderJsonRepository struct{}

func AgentConfigReaderJsonRepositoryGetInstance() *AgentConfigReaderJsonRepository {
    return &AgentConfigReaderJsonRepository{}
}

// DoesConfigFileExist solo "no existe" es ausencia; otro fallo (sin permiso para leer la carpeta) se propaga: no debe
// confundirse con que no haya fichero.
func (r *AgentConfigReaderJsonRepository) DoesConfigFileExist(pathConfigFile string) (bool, error) {
    fileInfo, err := os.Stat(pathConfigFile)
    if errors.Is(err, fs.ErrNotExist) {
        return false, nil
    }
    if err != nil {
        return false, err
    }
    return !fileInfo.IsDir(), nil
}

// GetAgentConfigEntity error si el fichero no se lee o no es el JSON esperado (sintaxis, tipos, claves).
func (r *AgentConfigReaderJsonRepository) GetAgentConfigEntity(pathConfigFile string) (*entities.AgentConfigEntity, error) {
    rawJson, err := os.ReadFile(pathConfigFile)
    if err != nil {
        return nil, err
    }

    jsonDecoder := json.NewDecoder(bytes.NewReader(rawJson))
    jsonDecoder.DisallowUnknownFields()
    agentConfigPrimitives := entities.AgentConfigPrimitives{}
    if err := jsonDecoder.Decode(&agentConfigPrimitives); err != nil {
        return nil, err
    }
    return entities.AgentConfigEntityFromPrimitives(agentConfigPrimitives), nil
}
