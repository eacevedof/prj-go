package collectdaemonevents

import sharedservices "siem-client/src/modules/shared/domain/services"

// CollectDaemonEventsPrimitives lo que imprime docker-collect de esta parte.
type CollectDaemonEventsPrimitives struct {
    IsDisabled    bool `json:"is_disabled"`
    DaemonEvents  int  `json:"daemon_events"`
    DroppedEvents int  `json:"dropped_events"`
    // lineas de GET /events que no eran JSON (se saltan)
    InvalidEventLines int      `json:"invalid_event_lines"`
    SpooledBatches    int      `json:"spooled_batches"`
    // fallos parciales de la pasada (un cursor ilegible: se lee desde ahora)
    Warnings          []string `json:"warnings"`
}

type CollectDaemonEventsResultDto struct {
    isDisabled        bool
    daemonEvents      int
    droppedEvents     int
    invalidEventLines int
    spooledBatches    int
    warnings          []string
}

func CollectDaemonEventsResultDtoFromPrimitives(primitives map[string]any) *CollectDaemonEventsResultDto {
    warnings, _ := primitives["warnings"].([]string)
    if warnings == nil {
        warnings = []string{}
    }
    return &CollectDaemonEventsResultDto{
        isDisabled:        sharedservices.GetInt(primitives, "isDisabled") == 1,
        daemonEvents:      sharedservices.GetInt(primitives, "daemonEvents"),
        droppedEvents:     sharedservices.GetInt(primitives, "droppedEvents"),
        invalidEventLines: sharedservices.GetInt(primitives, "invalidEventLines"),
        spooledBatches:    sharedservices.GetInt(primitives, "spooledBatches"),
        warnings:          warnings,
    }
}

func (d *CollectDaemonEventsResultDto) GetDaemonEvents() int {
    return d.daemonEvents
}

func (d *CollectDaemonEventsResultDto) GetDroppedEvents() int {
    return d.droppedEvents
}

func (d *CollectDaemonEventsResultDto) GetWarnings() []string {
    return d.warnings
}

func (d *CollectDaemonEventsResultDto) ToArray() CollectDaemonEventsPrimitives {
    return CollectDaemonEventsPrimitives{
        IsDisabled:        d.isDisabled,
        DaemonEvents:      d.daemonEvents,
        DroppedEvents:     d.droppedEvents,
        InvalidEventLines: d.invalidEventLines,
        SpooledBatches:    d.spooledBatches,
        Warnings:          d.warnings,
    }
}
