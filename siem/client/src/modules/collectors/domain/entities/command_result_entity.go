package entities

import sharedservices "siem-client/src/modules/shared/domain/services"

// CommandResultEntity lo que dejo una ejecucion de un comando programado.
type CommandResultEntity struct {
    output     string
    exitCode   int
    durationMs int
    isTimedOut bool
}

func CommandResultEntityFromPrimitives(primitives map[string]any) *CommandResultEntity {
    return &CommandResultEntity{
        // sin trim aqui: lo hace quien monta el evento (la salida puede empezar por espacios significativos)
        output:     sharedservices.ToString(primitives["output"]),
        exitCode:   sharedservices.GetInt(primitives, "exitCode"),
        durationMs: sharedservices.GetInt(primitives, "durationMs"),
        isTimedOut: sharedservices.GetInt(primitives, "isTimedOut") == 1,
    }
}

func (e *CommandResultEntity) GetOutput() string {
    return e.output
}

func (e *CommandResultEntity) GetExitCode() int {
    return e.exitCode
}

func (e *CommandResultEntity) GetDurationMs() int {
    return e.durationMs
}

func (e *CommandResultEntity) IsTimedOut() bool {
    return e.isTimedOut
}
