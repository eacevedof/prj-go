package repositories

import (
    "encoding/json"
    "errors"
    "io/fs"
    "os"

    "siem-client/src/modules/shared/infrastructure/components/dockersocket"

    "siem-client/src/modules/docker/domain/enums"
)

// DockerEngineReaderSocketRepository el motor de Docker de esta maquina: si su socket existe y su version (GET
// /version por el socket). Lo usa el inventario de versiones (infraversions).
type DockerEngineReaderSocketRepository struct{}

func DockerEngineReaderSocketRepositoryGetInstance() *DockerEngineReaderSocketRepository {
    return &DockerEngineReaderSocketRepository{}
}

// IsSocketPresent sin socket no hay Docker en esta maquina (no es un error: simplemente no hay contenedores). Un
// fallo de stat que no sea "no existe" (permisos) cuenta como presente: Docker esta, pero no responde.
func (r *DockerEngineReaderSocketRepository) IsSocketPresent(socketPath string) bool {
    _, err := os.Stat(socketPath)
    return !errors.Is(err, fs.ErrNotExist)
}

// GetEngineVersion la version del motor de Docker (GET /version: "27.3.1").
func (r *DockerEngineReaderSocketRepository) GetEngineVersion(socketPath string) (string, error) {
    body, err := dockersocket.GetInstance(socketPath).GetBody(enums.DockerApiPathEnum.VERSION)
    if err != nil {
        return "", err
    }
    versionInfo := map[string]any{}
    if err := json.Unmarshal(body, &versionInfo); err != nil {
        return "", err
    }
    version, _ := versionInfo[enums.DockerInspectKeyEnum.VERSION].(string)
    return version, nil
}
