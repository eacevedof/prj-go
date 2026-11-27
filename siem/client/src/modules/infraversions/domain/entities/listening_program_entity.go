package entities

import (
    "path/filepath"
    "slices"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/infraversions/domain/enums"
)

// ListeningProgramEntity un programa del host (fuera de contenedores) que escucha en uno o mas puertos: todos sus
// procesos juntos (los workers de nginx comparten el socket del maestro). pid = el mas bajo.
type ListeningProgramEntity struct {
    pid         int
    processName string
    exe         string
    ports       []string
    isExposed   bool
}

// ListeningProgramEntityFromPrimitives claves de ListeningProgramKeyEnum (pid, process_name y exe); sin puertos.
func ListeningProgramEntityFromPrimitives(primitives map[string]any) *ListeningProgramEntity {
    return &ListeningProgramEntity{
        pid:         sharedservices.GetInt(primitives, enums.ListeningProgramKeyEnum.PID),
        processName: sharedservices.GetTrimmedString(primitives, enums.ListeningProgramKeyEnum.PROCESS_NAME),
        exe:         sharedservices.GetTrimmedString(primitives, enums.ListeningProgramKeyEnum.EXE),
        ports:       []string{},
    }
}

// AddPort un puerto mas (sin repetir); con uno solo que no sea de loopback, el programa se ve desde fuera.
func (e *ListeningProgramEntity) AddPort(port string, isLoopback bool, pid int) {
    if !slices.Contains(e.ports, port) {
        e.ports = append(e.ports, port)
        slices.Sort(e.ports)
    }
    if !isLoopback {
        e.isExposed = true
    }
    if pid > 0 && pid < e.pid {
        e.pid = pid
    }
}

func (e *ListeningProgramEntity) GetPid() int {
    return e.pid
}

func (e *ListeningProgramEntity) GetProcessName() string {
    return e.processName
}

func (e *ListeningProgramEntity) GetExe() string {
    return e.exe
}

// GetProgramName el nombre del ejecutable (php-fpm8.2), o el del proceso si no se ha podido leer /proc/<pid>/exe.
func (e *ListeningProgramEntity) GetProgramName() string {
    if e.exe != "" {
        return filepath.Base(e.exe)
    }
    return e.processName
}

func (e *ListeningProgramEntity) GetPorts() []string {
    return slices.Clone(e.ports)
}

func (e *ListeningProgramEntity) IsExposed() bool {
    return e.isExposed
}
