package repositories

import (
    "encoding/json"
    "errors"
    "fmt"
    "io/fs"
    "net/url"
    "os"
    "strconv"
    "strings"
    "sync"
    "time"

    sharedservices "siem-client/src/modules/shared/domain/services"
    "siem-client/src/modules/shared/infrastructure/components/dockersocket"

    "siem-client/src/modules/docker/domain/enums"
    "siem-client/src/modules/docker/domain/entities"
)

// ContainersReaderSocketRepository contenedores, sus recursos, sus logs y la version del motor, de la API de Docker
// por el socket (solo GET). Lo usan los colectores de Docker y el inventario de versiones (infraversions).
type ContainersReaderSocketRepository struct{}

// inspectMaxAge un inspect cacheado se pide de nuevo como tarde a este tiempo, aunque su resumen no haya cambiado
const inspectMaxAge = 60 * time.Second

// cachedInspect el inspect de un contenedor y la firma de su resumen de la lista (State + Status) cuando se pidio
type cachedInspect struct {
    summarySignature string
    inspectedAt      time.Time
    inspect          map[string]any
}

// inspectCache por socket y contenedor: la lista (barata) se pide en cada pasada, pero el inspect (un JSON grande que
// decodificar) solo cuando cambia State o Status del resumen, que ya reflejan arranques, paradas, reinicios y health
// ("Up 2 hours (healthy)"), o pasa inspectMaxAge. Asi estados, logs e inventario no repiten 2-3 inspects por
// contenedor cada pocos segundos. Vive mientras el proceso (agent-run); los contenedores que ya no salen se olvidan.
var (
    inspectCacheMutex sync.Mutex
    inspectCache      = map[string]cachedInspect{}
)

func ContainersReaderSocketRepositoryGetInstance() *ContainersReaderSocketRepository {
    return &ContainersReaderSocketRepository{}
}

// IsSocketPresent sin socket no hay Docker en esta maquina (no es un error: simplemente no hay contenedores). Un
// fallo de stat que no sea "no existe" (permisos) cuenta como presente: Docker esta, pero no responde.
func (r *ContainersReaderSocketRepository) IsSocketPresent(socketPath string) bool {
    _, err := os.Stat(socketPath)
    return !errors.Is(err, fs.ErrNotExist)
}

// GetAllContainerEntities todos los contenedores (tambien los parados) y los ids de los que no se han podido
// inspeccionar. La lista no trae health, OOM, reinicios ni TTY: se pide el inspect de cada uno. Quien llama conserva el
// estado anterior de los omitidos: no son bajas (siem-howto §2.8).
func (r *ContainersReaderSocketRepository) GetAllContainerEntities(socketPath string) ([]*entities.ContainerEntity, []string, error) {
    inspects, skippedContainerSummaries, err := r.getContainerInspects(socketPath, enums.DockerApiPathEnum.ALL_CONTAINERS)
    if err != nil {
        return nil, nil, err
    }
    containerEntities := make([]*entities.ContainerEntity, 0, len(inspects))
    for _, inspect := range inspects {
        containerEntities = append(containerEntities, entities.ContainerEntityFromInspect(inspect))
    }
    skippedContainerIds := make([]string, 0, len(skippedContainerSummaries))
    for _, containerSummary := range skippedContainerSummaries {
        skippedContainerIds = append(skippedContainerIds, r.getSummaryContainerId(containerSummary))
    }
    return containerEntities, skippedContainerIds, nil
}

// GetRunningContainerInspects el inspect (JSON ya decodificado) de los contenedores en marcha y los nombres de los que
// no se han podido inspeccionar (el inventario conserva sus piezas de la pasada anterior: no son bajas). Error si
// Docker no responde.
func (r *ContainersReaderSocketRepository) GetRunningContainerInspects(socketPath string) ([]map[string]any, []string, error) {
    inspects, skippedContainerSummaries, err := r.getContainerInspects(socketPath, enums.DockerApiPathEnum.RUNNING_CONTAINERS)
    if err != nil {
        return nil, nil, err
    }
    skippedContainerNames := make([]string, 0, len(skippedContainerSummaries))
    for _, containerSummary := range skippedContainerSummaries {
        skippedContainerNames = append(skippedContainerNames, r.getSummaryContainerName(containerSummary, r.getSummaryContainerId(containerSummary)))
    }
    return inspects, skippedContainerNames, nil
}

// GetEngineVersion la version del motor de Docker (GET /version: "27.3.1").
func (r *ContainersReaderSocketRepository) GetEngineVersion(socketPath string) (string, error) {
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

// GetContainerRawStats una muestra (one-shot: no espera al segundo de muestreo de docker stats).
func (r *ContainersReaderSocketRepository) GetContainerRawStats(socketPath string, containerId string) (map[string]any, error) {
    body, err := dockersocket.GetInstance(socketPath).GetBody(r.getContainerPath(containerId, enums.DockerApiPathEnum.STATS_SUFFIX))
    if err != nil {
        return nil, err
    }
    rawStats := map[string]any{}
    if err := json.Unmarshal(body, &rawStats); err != nil {
        return nil, err
    }
    return rawStats, nil
}

// GetContainerLogsBody las lineas desde since (incluida: Docker la repite; el servicio descarta la ya enviada) y como
// mucho las ultimas maxLines. since cero = desde el principio. Con marcas de tiempo (sirven de cursor).
func (r *ContainersReaderSocketRepository) GetContainerLogsBody(socketPath string, containerId string, since time.Time, maxLines int) ([]byte, error) {
    query := url.Values{}
    query.Set(enums.DockerApiQueryEnum.STDOUT, enums.DockerApiQueryEnum.IS_ENABLED)
    query.Set(enums.DockerApiQueryEnum.STDERR, enums.DockerApiQueryEnum.IS_ENABLED)
    query.Set(enums.DockerApiQueryEnum.TIMESTAMPS, enums.DockerApiQueryEnum.IS_ENABLED)
    query.Set(enums.DockerApiQueryEnum.TAIL, strconv.Itoa(maxLines))
    if !since.IsZero() {
        query.Set(enums.DockerApiQueryEnum.SINCE, r.getUnixWithNanos(since))
    }
    return dockersocket.GetInstance(socketPath).GetBody(r.getContainerPath(containerId, enums.DockerApiPathEnum.LOGS_SUFFIX) + query.Encode())
}

// getUnixWithNanos "1794768571.042000000": el formato de since que acepta Docker.
func (r *ContainersReaderSocketRepository) getUnixWithNanos(moment time.Time) string {
    return fmt.Sprintf(enums.DockerApiQueryEnum.UNIX_WITH_NANOS, moment.Unix(), moment.Nanosecond())
}

// getContainerInspects la lista de listPath y el inspect de cada contenedor que sigue ahi. Un inspect que falla (el
// contenedor ha desaparecido entre la lista y su inspect, o Docker no lo devuelve) no tumba la pasada: el contenedor
// se omite y su resumen de la lista va en skippedContainerSummaries para que quien llama no lo de por borrado
// (siem-howto §2.8).
func (r *ContainersReaderSocketRepository) getContainerInspects(socketPath string, listPath string) ([]map[string]any, []map[string]any, error) {
    dockerSocketClient := dockersocket.GetInstance(socketPath)
    body, err := dockerSocketClient.GetBody(listPath)
    if err != nil {
        return nil, nil, err
    }
    containerSummaries := []map[string]any{}
    if err := json.Unmarshal(body, &containerSummaries); err != nil {
        return nil, nil, err
    }

    inspects := make([]map[string]any, 0, len(containerSummaries))
    skippedContainerSummaries := []map[string]any{}
    now := time.Now()
    r.forgetExpiredInspects(now)
    for _, containerSummary := range containerSummaries {
        inspect, err := r.getCachedContainerInspect(dockerSocketClient, socketPath, containerSummary, now)
        if err != nil {
            skippedContainerSummaries = append(skippedContainerSummaries, containerSummary)
            continue
        }
        inspects = append(inspects, inspect)
    }
    return inspects, skippedContainerSummaries, nil
}

// getCachedContainerInspect el inspect cacheado si el resumen (State + Status) no ha cambiado y no ha caducado; si no,
// lo pide y lo cachea. Un inspect que falla no se cachea (y no tumba el que hubiera: se reintenta en la siguiente).
func (r *ContainersReaderSocketRepository) getCachedContainerInspect(dockerSocketClient *dockersocket.DockerSocketClient, socketPath string, containerSummary map[string]any, now time.Time) (map[string]any, error) {
    containerId := r.getSummaryContainerId(containerSummary)
    cacheKey := socketPath + "|" + containerId
    summarySignature := sharedservices.ToString(containerSummary[enums.DockerInspectKeyEnum.STATE]) + "|" +
        sharedservices.ToString(containerSummary[enums.DockerInspectKeyEnum.STATUS])

    inspectCacheMutex.Lock()
    cached, isCached := inspectCache[cacheKey]
    inspectCacheMutex.Unlock()
    if isCached && cached.summarySignature == summarySignature && now.Sub(cached.inspectedAt) < inspectMaxAge {
        return cached.inspect, nil
    }

    inspect, err := r.getContainerInspect(dockerSocketClient, containerId)
    if err != nil {
        return nil, err
    }
    inspectCacheMutex.Lock()
    inspectCache[cacheKey] = cachedInspect{summarySignature: summarySignature, inspectedAt: now, inspect: inspect}
    inspectCacheMutex.Unlock()
    return inspect, nil
}

// forgetExpiredInspects fuera los caducados: asi no crece con contenedores que ya no existen (se pedirian igual).
func (r *ContainersReaderSocketRepository) forgetExpiredInspects(now time.Time) {
    inspectCacheMutex.Lock()
    defer inspectCacheMutex.Unlock()
    for cacheKey, cached := range inspectCache {
        if now.Sub(cached.inspectedAt) >= inspectMaxAge {
            delete(inspectCache, cacheKey)
        }
    }
}

func (r *ContainersReaderSocketRepository) getContainerInspect(dockerSocketClient *dockersocket.DockerSocketClient, containerId string) (map[string]any, error) {
    inspectBody, err := dockerSocketClient.GetBody(r.getContainerPath(containerId, enums.DockerApiPathEnum.INSPECT_SUFFIX))
    if err != nil {
        return nil, err
    }
    inspect := map[string]any{}
    if err := json.Unmarshal(inspectBody, &inspect); err != nil {
        return nil, err
    }
    return inspect, nil
}

// getSummaryContainerId el id del contenedor en su resumen de la lista.
func (r *ContainersReaderSocketRepository) getSummaryContainerId(containerSummary map[string]any) string {
    containerId, _ := containerSummary[enums.DockerInspectKeyEnum.ID].(string)
    return containerId
}

// getSummaryContainerName el primer nombre de la lista sin la barra ("/cont-nginx" -> cont-nginx); sin nombre, el id.
func (r *ContainersReaderSocketRepository) getSummaryContainerName(containerSummary map[string]any, containerId string) string {
    names, _ := containerSummary[enums.DockerInspectKeyEnum.NAMES].([]any)
    if len(names) > 0 {
        if name := strings.TrimPrefix(strings.TrimSpace(sharedservices.ToString(names[0])), enums.INSPECT_NAME_PREFIX); name != "" {
            return name
        }
    }
    return containerId
}

// getContainerPath /containers/<id><suffix> (el id escapado).
func (r *ContainersReaderSocketRepository) getContainerPath(containerId string, suffix string) string {
    return enums.DockerApiPathEnum.CONTAINERS_PREFIX + url.PathEscape(containerId) + suffix
}
