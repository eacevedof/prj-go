package collectinfraversions

import sharedservices "siem-client/src/modules/shared/domain/services"

// CollectInfraVersionsPrimitives lo que imprime infra-versions-collect (claves en este orden).
type CollectInfraVersionsPrimitives struct {
    IsDisabled             bool             `json:"is_disabled"`
    IsSampled              bool             `json:"is_sampled"`
    IsUnavailable          bool             `json:"is_unavailable"`
    ComponentsCount        int              `json:"components"`
    ExposedComponentsCount int              `json:"exposed_components"`
    Detected               int              `json:"detected"`
    Changed                int              `json:"changed"`
    Removed                int              `json:"removed"`
    Present                int              `json:"present"`
    DockerWarning          string           `json:"docker_warning"`
    UnreadableProcesses    int              `json:"unreadable_processes"`
    Warnings               []string         `json:"warnings"`
    SpooledBatches         int              `json:"spooled_batches"`
    Results                []map[string]any `json:"results"`
}

type CollectInfraVersionsResultDto struct {
    // sin monitor infra_versions en la config: no se inventaria (y el estado se ha borrado)
    isDisabled bool
    // se ha hecho el inventario en esta pasada (si no tocaba por el intervalo, false)
    isSampled bool
    // se ha mandado el aviso (unico) de que en este sistema no se puede inventariar
    isUnavailable bool
    // piezas inventariadas despues de esta pasada, y cuantas se ven desde fuera
    componentsCount        int
    exposedComponentsCount int
    detected               int
    changed                int
    removed                int
    present                int
    // Docker no ha respondido: sus piezas se dan por iguales que en la pasada anterior
    dockerWarning string
    // procesos cuyos sockets no se han podido leer (sin root): sus programas no salen
    unreadableProcesses int
    // fallos parciales de la pasada (contenedor sin inspect, cgroup ilegible, --version que falla): la pasada sigue
    warnings            []string
    spooledBatches      int
    // los eventos infra_component de esta pasada (solo primitivos)
    results []map[string]any
}

func CollectInfraVersionsResultDtoFromPrimitives(primitives map[string]any) *CollectInfraVersionsResultDto {
    results, _ := primitives["results"].([]map[string]any)
    if results == nil {
        results = []map[string]any{}
    }
    warnings, _ := primitives["warnings"].([]string)
    if warnings == nil {
        warnings = []string{}
    }
    return &CollectInfraVersionsResultDto{
        isDisabled:             sharedservices.GetInt(primitives, "isDisabled") == 1,
        isSampled:              sharedservices.GetInt(primitives, "isSampled") == 1,
        isUnavailable:          sharedservices.GetInt(primitives, "isUnavailable") == 1,
        componentsCount:        sharedservices.GetInt(primitives, "componentsCount"),
        exposedComponentsCount: sharedservices.GetInt(primitives, "exposedComponentsCount"),
        detected:               sharedservices.GetInt(primitives, "detected"),
        changed:                sharedservices.GetInt(primitives, "changed"),
        removed:                sharedservices.GetInt(primitives, "removed"),
        present:                sharedservices.GetInt(primitives, "present"),
        dockerWarning:          sharedservices.GetTrimmedString(primitives, "dockerWarning"),
        unreadableProcesses:    sharedservices.GetInt(primitives, "unreadableProcesses"),
        warnings:               warnings,
        spooledBatches:         sharedservices.GetInt(primitives, "spooledBatches"),
        results:                results,
    }
}

func (d *CollectInfraVersionsResultDto) IsDisabled() bool {
    return d.isDisabled
}

func (d *CollectInfraVersionsResultDto) IsSampled() bool {
    return d.isSampled
}

func (d *CollectInfraVersionsResultDto) IsUnavailable() bool {
    return d.isUnavailable
}

func (d *CollectInfraVersionsResultDto) GetComponentsCount() int {
    return d.componentsCount
}

func (d *CollectInfraVersionsResultDto) GetExposedComponentsCount() int {
    return d.exposedComponentsCount
}

func (d *CollectInfraVersionsResultDto) GetDetected() int {
    return d.detected
}

func (d *CollectInfraVersionsResultDto) GetChanged() int {
    return d.changed
}

func (d *CollectInfraVersionsResultDto) GetRemoved() int {
    return d.removed
}

func (d *CollectInfraVersionsResultDto) GetPresent() int {
    return d.present
}

func (d *CollectInfraVersionsResultDto) GetDockerWarning() string {
    return d.dockerWarning
}

func (d *CollectInfraVersionsResultDto) GetUnreadableProcesses() int {
    return d.unreadableProcesses
}

func (d *CollectInfraVersionsResultDto) GetWarnings() []string {
    return d.warnings
}

func (d *CollectInfraVersionsResultDto) ToArray() CollectInfraVersionsPrimitives {
    return CollectInfraVersionsPrimitives{
        IsDisabled:             d.isDisabled,
        IsSampled:              d.isSampled,
        IsUnavailable:          d.isUnavailable,
        ComponentsCount:        d.componentsCount,
        ExposedComponentsCount: d.exposedComponentsCount,
        Detected:               d.detected,
        Changed:                d.changed,
        Removed:                d.removed,
        Present:                d.present,
        DockerWarning:          d.dockerWarning,
        UnreadableProcesses:    d.unreadableProcesses,
        Warnings:               d.warnings,
        SpooledBatches:         d.spooledBatches,
        Results:                d.results,
    }
}
