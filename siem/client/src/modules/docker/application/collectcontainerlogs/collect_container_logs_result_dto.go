package collectcontainerlogs

import sharedservices "siem-client/src/modules/shared/domain/services"

// CollectContainerLogsPrimitives lo que imprime docker-collect de esta parte.
type CollectContainerLogsPrimitives struct {
    IsDisabled     bool     `json:"is_disabled"`
    ContainersRead int      `json:"containers_read"`
    LogLines       int      `json:"log_lines"`
    SpooledBatches int      `json:"spooled_batches"`
    // fallos parciales de la pasada (un log que no se ha podido leer): el contenedor se salta y conserva su cursor
    Warnings       []string `json:"warnings"`
}

type CollectContainerLogsResultDto struct {
    isDisabled     bool
    containersRead int
    logLines       int
    spooledBatches int
    warnings       []string
}

func CollectContainerLogsResultDtoFromPrimitives(primitives map[string]any) *CollectContainerLogsResultDto {
    warnings, _ := primitives["warnings"].([]string)
    if warnings == nil {
        warnings = []string{}
    }
    return &CollectContainerLogsResultDto{
        isDisabled:     sharedservices.GetInt(primitives, "isDisabled") == 1,
        containersRead: sharedservices.GetInt(primitives, "containersRead"),
        logLines:       sharedservices.GetInt(primitives, "logLines"),
        spooledBatches: sharedservices.GetInt(primitives, "spooledBatches"),
        warnings:       warnings,
    }
}

func (d *CollectContainerLogsResultDto) GetLogLines() int {
    return d.logLines
}

func (d *CollectContainerLogsResultDto) GetWarnings() []string {
    return d.warnings
}

func (d *CollectContainerLogsResultDto) ToArray() CollectContainerLogsPrimitives {
    return CollectContainerLogsPrimitives{
        IsDisabled:     d.isDisabled,
        ContainersRead: d.containersRead,
        LogLines:       d.logLines,
        SpooledBatches: d.spooledBatches,
        Warnings:       d.warnings,
    }
}
