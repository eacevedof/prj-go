package server

import (
    "net"
    "os"
)

// ServerIdentifier nombre e ip de la maquina que ejecuta la app: en un contenedor, su hostname y su ip en la red de
// docker.
type ServerIdentifier struct{}

func GetInstance() *ServerIdentifier {
    return &ServerIdentifier{}
}

func (s *ServerIdentifier) GetServerName() (string, error) {
    return os.Hostname()
}

// GetServerIp la primera IPv4 del hostname. Error si no hay hostname o no se resuelve; si se resuelve pero sin
// IPv4, el propio nombre (como gethostbyname()).
func (s *ServerIdentifier) GetServerIp() (string, error) {
    serverName, err := s.GetServerName()
    if err != nil {
        return "", err
    }
    addresses, err := net.LookupHost(serverName)
    if err != nil {
        return "", err
    }
    for _, address := range addresses {
        if ip := net.ParseIP(address); ip != nil && ip.To4() != nil {
            return address, nil
        }
    }
    return serverName, nil
}
