package repositories

import (
    "bufio"
    "bytes"
    "encoding/json"
    "fmt"
    "net/url"
    "time"

    "siem-client/src/modules/shared/infrastructure/components/dockersocket"

    "siem-client/src/modules/docker/domain/enums"
)

// DaemonEventsReaderSocketRepository eventos del daemon (GET /events). Con until, Docker devuelve los eventos del
// intervalo (un JSON por linea) y cierra: no hace falta mantener el stream abierto entre pasadas.
type DaemonEventsReaderSocketRepository struct{}

func DaemonEventsReaderSocketRepositoryGetInstance() *DaemonEventsReaderSocketRepository {
    return &DaemonEventsReaderSocketRepository{}
}

// GetRawDaemonEvents los eventos entre since y until, con nanosegundos (con segundos enteros, un evento en la fraccion
// entre dos ventanas no entraba en ninguna: se perdio un "start"), y cuantas lineas no vacias no eran JSON (se saltan).
// Error si la respuesta no se puede leer entera (una linea mayor que el buffer): quien llama no avanza since, o
// perderia los eventos que vienen detras.
func (r *DaemonEventsReaderSocketRepository) GetRawDaemonEvents(socketPath string, since time.Time, until time.Time) ([]map[string]any, int, error) {
    query := url.Values{}
    query.Set(enums.DockerApiQueryEnum.SINCE, r.getUnixWithNanos(since))
    query.Set(enums.DockerApiQueryEnum.UNTIL, r.getUnixWithNanos(until))
    body, err := dockersocket.GetInstance(socketPath).GetBody(enums.DockerApiPathEnum.EVENTS + query.Encode())
    if err != nil {
        return nil, 0, err
    }

    rawDaemonEvents := []map[string]any{}
    invalidLines := 0
    scanner := bufio.NewScanner(bytes.NewReader(body))
    scanner.Buffer(make([]byte, enums.DockerLimitEnum.EVENTS_SCANNER_INITIAL_BYTES), enums.DockerLimitEnum.EVENTS_SCANNER_MAX_LINE_BYTES)
    for scanner.Scan() {
        if len(bytes.TrimSpace(scanner.Bytes())) == 0 {
            continue
        }
        rawDaemonEvent := map[string]any{}
        if json.Unmarshal(scanner.Bytes(), &rawDaemonEvent) != nil {
            invalidLines++
            continue
        }
        rawDaemonEvents = append(rawDaemonEvents, rawDaemonEvent)
    }
    if err := scanner.Err(); err != nil {
        return nil, 0, err
    }
    return rawDaemonEvents, invalidLines, nil
}

// getUnixWithNanos "1794768571.042000000": el formato de since/until que acepta Docker.
func (r *DaemonEventsReaderSocketRepository) getUnixWithNanos(moment time.Time) string {
    return fmt.Sprintf(enums.DockerApiQueryEnum.UNIX_WITH_NANOS, moment.Unix(), moment.Nanosecond())
}
