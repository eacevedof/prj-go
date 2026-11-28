package dockersocket

import (
    "context"
    "fmt"
    "io"
    "net"
    "net/http"
    "time"
)

const (
    // el host da igual: la conexion va al socket; la API sin version (/containers/json) usa la del daemon
    baseUrl        = "http://docker"
    requestTimeout = 20 * time.Second
    // un log o una lista de eventos enormes no deben tumbar el agente
    maxResponseBytes = 16 << 20
    // el error de una respuesta distinta de 200: ruta, codigo y cuerpo
    unexpectedStatusMessage = "GET %s answered %d: %s"
    dialTimeout             = 5 * time.Second
    socketNetwork           = "unix"
    maxIdleConnections      = 4
)

// DockerSocketRequester GET a la API de Docker Engine por su socket unix (/var/run/docker.sock), solo con la stdlib.
// Solo lectura: el agente nunca crea, para ni borra nada. Una instancia por socket (reutiliza conexiones).
type DockerSocketRequester struct {
    httpClient *http.Client
}

var requestersBySocketPath = map[string]*DockerSocketRequester{}

func GetInstance(socketPath string) *DockerSocketRequester {
    if dockerSocketRequester, isCreated := requestersBySocketPath[socketPath]; isCreated {
        return dockerSocketRequester
    }
    dialer := &net.Dialer{Timeout: dialTimeout}
    dockerSocketRequester := &DockerSocketRequester{
        httpClient: &http.Client{
            Timeout: requestTimeout,
            Transport: &http.Transport{
                DialContext: func(ctx context.Context, _ string, _ string) (net.Conn, error) {
                    return dialer.DialContext(ctx, socketNetwork, socketPath)
                },
                MaxIdleConns: maxIdleConnections,
            },
        },
    }
    requestersBySocketPath[socketPath] = dockerSocketRequester
    return dockerSocketRequester
}

// GetBody el cuerpo de GET path (p. ej. /containers/json?all=1). Error si no conecta o si no responde 200.
func (c *DockerSocketRequester) GetBody(path string) ([]byte, error) {
    response, err := c.httpClient.Get(baseUrl + path)
    if err != nil {
        return nil, err
    }
    defer response.Body.Close()

    body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
    if err != nil {
        return nil, err
    }
    if response.StatusCode != http.StatusOK {
        return nil, fmt.Errorf(unexpectedStatusMessage, path, response.StatusCode, string(body))
    }
    return body, nil
}
