package repositories

import (
    "context"
    "errors"
    "os/exec"
    "time"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/infraversions/domain/enums"
)

// ProgramVersionReaderExecRepository lanza `<exe> <args>` (p. ej. /usr/sbin/nginx -v) para que el programa diga su
// version. Sin shell (exe y args van tal cual: nada que interpretar) y con tiempo maximo. Solo se llama con programas
// conocidos (NativeProgramRuleEnum), con la ruta absoluta (sin enlaces) de /proc/<pid>/exe y solo si
// ExecutableTrustChecker la da por buena (de root y que nadie mas pueda escribir): el agente corre como root.
type ProgramVersionReaderExecRepository struct{}

func ProgramVersionReaderExecRepositoryGetInstance() *ProgramVersionReaderExecRepository {
    return &ProgramVersionReaderExecRepository{}
}

// GetVersionOutput stdout + stderr (nginx -v y java -version escriben en stderr), recortado. Un codigo de salida
// distinto de 0 (*exec.ExitError) no es un error: lo que vale es el texto. Error si no arranca (no existe, sin
// permiso) o se pasa de tiempo: la pieza sale sin version y el servicio lo anota como aviso.
func (r *ProgramVersionReaderExecRepository) GetVersionOutput(exe string, args []string) (string, error) {
    timeoutContext, cancel := context.WithTimeout(context.Background(), enums.VERSION_COMMAND_TIMEOUT_SECONDS*time.Second)
    defer cancel()

    command := exec.CommandContext(timeoutContext, exe, args...)
    command.WaitDelay = enums.VERSION_COMMAND_WAIT_DELAY_SECONDS * time.Second
    output, err := command.CombinedOutput()
    if timeoutContext.Err() != nil {
        return "", errors.New(sharedservices.Tr(enums.InfraVersionsMessageEnum.VERSION_COMMAND_TIMED_OUT_AFTER_X, enums.VERSION_COMMAND_TIMEOUT_SECONDS))
    }
    var exitError *exec.ExitError
    if err != nil && !errors.As(err, &exitError) {
        return "", err
    }
    if len(output) > enums.VERSION_COMMAND_MAX_OUTPUT_BYTES {
        output = output[:enums.VERSION_COMMAND_MAX_OUTPUT_BYTES]
    }
    return string(output), nil
}
