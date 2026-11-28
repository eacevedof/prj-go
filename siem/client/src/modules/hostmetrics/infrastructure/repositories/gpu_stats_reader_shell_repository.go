package repositories

import (
    "errors"
    "strings"

    sharedservices "siem-client/src/modules/shared/domain/services"
    "siem-client/src/modules/shared/infrastructure/components/shellrunner"

    "siem-client/src/modules/hostmetrics/domain/enums"
)

// GpuStatsReaderShellRepository las GPUs NVIDIA del host por nvidia-smi (el unico origen soportado). Sin la
// herramienta (host sin GPU o sin drivers) la shell devuelve un codigo distinto de 0: es un error.
type GpuStatsReaderShellRepository struct {
    shellRunner *shellrunner.ShellRunner
}

func GpuStatsReaderShellRepositoryGetInstance() *GpuStatsReaderShellRepository {
    return &GpuStatsReaderShellRepository{shellRunner: shellrunner.GetInstance()}
}

// GetNvidiaSmiOutput una linea csv por GPU. Error (con la primera linea de lo que dijo la shell) si no arranca, tarda
// mas de 10 s o sale con codigo distinto de 0.
func (r *GpuStatsReaderShellRepository) GetNvidiaSmiOutput() (string, error) {
    shellRunResult, err := r.shellRunner.Run(enums.NvidiaSmiEnum.COMMAND, enums.NvidiaSmiEnum.TIMEOUT_SECONDS)
    if err != nil {
        return "", err
    }
    if shellRunResult.IsTimedOut {
        return "", errors.New(sharedservices.Tr(enums.HostMetricsMessageEnum.TIMEOUT))
    }
    if shellRunResult.ExitCode != 0 {
        firstLine, _, _ := strings.Cut(strings.TrimSpace(shellRunResult.Output), "\n")
        if len(firstLine) > enums.NvidiaSmiEnum.ERROR_MAX_CHARACTERS {
            firstLine = firstLine[:enums.NvidiaSmiEnum.ERROR_MAX_CHARACTERS]
        }
        if firstLine == "" {
            firstLine = sharedservices.Tr(enums.HostMetricsMessageEnum.EXIT_CODE_X, shellRunResult.ExitCode)
        }
        return "", errors.New(strings.TrimSpace(firstLine))
    }
    return shellRunResult.Output, nil
}
