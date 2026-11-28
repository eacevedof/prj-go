package server

import (
    "net"
    "os"
    "path/filepath"
)

// ServerIdentifier nombre e ip de la maquina que ejecuta la app. Si el sistema no los da, devuelve el error: quien
// llama decide si es grave.
type ServerIdentifier struct{}

func GetInstance() *ServerIdentifier {
    return &ServerIdentifier{}
}

func (s *ServerIdentifier) GetServerName() (string, error) {
    return os.Hostname()
}

// GetServerIp la primera IPv4 del hostname, o el propio nombre si no tiene ninguna. error si el nombre no se resuelve.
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

// GetExecutablePath ruta absoluta del binario que se esta ejecutando (symlinks resueltos). Viaja al backend para que
// el panel diga donde desinstalar el agente.
func (s *ServerIdentifier) GetExecutablePath() (string, error) {
    executable, err := os.Executable()
    if err != nil {
        return "", err
    }
    return filepath.EvalSymlinks(executable)
}
