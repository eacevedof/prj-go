package collectcontainerstats

import sharedservices "siem-client/src/modules/shared/domain/services"

// CollectContainerStatsPrimitives lo que imprime docker-collect de esta parte.
type CollectContainerStatsPrimitives struct {
    IsDisabled        bool             `json:"is_disabled"`
    IsNotDue          bool             `json:"is_not_due"`
    SampledContainers int              `json:"sampled_containers"`
    SpooledBatches    int              `json:"spooled_batches"`
    // fallos parciales de la pasada (unos stats que no se han podido leer): el contenedor conserva su ultima cpu
    Warnings          []string         `json:"warnings"`
    Results           []map[string]any `json:"results"`
}

type CollectContainerStatsResultDto struct {
    isDisabled        bool
    isNotDue          bool
    sampledContainers int
    spooledBatches    int
    warnings          []string
    results           []map[string]any
}

func CollectContainerStatsResultDtoFromPrimitives(primitives map[string]any) *CollectContainerStatsResultDto {
    results, _ := primitives["results"].([]map[string]any)
    if results == nil {
        results = []map[string]any{}
    }
    warnings, _ := primitives["warnings"].([]string)
    if warnings == nil {
        warnings = []string{}
    }
    return &CollectContainerStatsResultDto{
        isDisabled:        sharedservices.GetInt(primitives, "isDisabled") == 1,
        isNotDue:          sharedservices.GetInt(primitives, "isNotDue") == 1,
        sampledContainers: sharedservices.GetInt(primitives, "sampledContainers"),
        spooledBatches:    sharedservices.GetInt(primitives, "spooledBatches"),
        warnings:          warnings,
        results:           results,
    }
}

func (d *CollectContainerStatsResultDto) GetSampledContainers() int {
    return d.sampledContainers
}

func (d *CollectContainerStatsResultDto) GetWarnings() []string {
    return d.warnings
}

func (d *CollectContainerStatsResultDto) ToArray() CollectContainerStatsPrimitives {
    return CollectContainerStatsPrimitives{
        IsDisabled:        d.isDisabled,
        IsNotDue:          d.isNotDue,
        SampledContainers: d.sampledContainers,
        SpooledBatches:    d.spooledBatches,
        Warnings:          d.warnings,
        Results:           d.results,
    }
}
