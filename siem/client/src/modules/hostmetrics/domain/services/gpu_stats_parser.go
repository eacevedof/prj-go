package services

import (
    "strconv"
    "strings"

    "siem-client/src/modules/hostmetrics/domain/enums"
)

// GpuStat una GPU de la salida de nvidia-smi. Un dato que la tarjeta no da ("[N/A]") queda en -1 (MemoryPercent
// tambien si falta la memoria usada o la total).
type GpuStat struct {
    Name               string
    UtilizationPercent float64
    MemoryUsedMib      float64
    MemoryTotalMib     float64
    MemoryPercent      float64
    TemperatureCelsius float64
}

// GpuStatsParser lee la salida de
// nvidia-smi --query-gpu=name,utilization.gpu,memory.used,memory.total,temperature.gpu --format=csv,noheader,nounits
// (una linea por GPU: "NVIDIA GeForce RTX 4090, 45, 3012, 24564, 61").
type GpuStatsParser struct {
    metricValueRounder *MetricValueRounder
}

func GpuStatsParserGetInstance() *GpuStatsParser {
    return &GpuStatsParser{metricValueRounder: MetricValueRounderGetInstance()}
}

// GetGpuStats las GPUs con un % de uso legible; una linea que no tiene los 5 campos o cuyo uso no es un numero se
// ignora.
func (p *GpuStatsParser) GetGpuStats(nvidiaSmiOutput string) []GpuStat {
    gpuStats := []GpuStat{}
    for _, line := range strings.Split(nvidiaSmiOutput, "\n") {
        fields := strings.Split(line, enums.NvidiaSmiEnum.FIELD_SEPARATOR)
        if len(fields) < enums.NvidiaSmiEnum.FIELDS {
            continue
        }
        utilizationPercent := p.getNumberOrMinusOne(fields[enums.NvidiaSmiEnum.UTILIZATION_INDEX])
        if utilizationPercent < 0 {
            continue
        }
        memoryUsedMib := p.getNumberOrMinusOne(fields[enums.NvidiaSmiEnum.MEMORY_USED_INDEX])
        memoryTotalMib := p.getNumberOrMinusOne(fields[enums.NvidiaSmiEnum.MEMORY_TOTAL_INDEX])
        gpuStats = append(gpuStats, GpuStat{
            Name:               strings.TrimSpace(fields[enums.NvidiaSmiEnum.NAME_INDEX]),
            UtilizationPercent: utilizationPercent,
            MemoryUsedMib:      memoryUsedMib,
            MemoryTotalMib:     memoryTotalMib,
            MemoryPercent:      p.getMemoryPercent(memoryUsedMib, memoryTotalMib),
            TemperatureCelsius: p.getNumberOrMinusOne(fields[enums.NvidiaSmiEnum.TEMPERATURE_INDEX]),
        })
    }
    return gpuStats
}

// GetBusiestGpuStat la mas cargada (su % es el value del evento); false si no hay ninguna.
func (p *GpuStatsParser) GetBusiestGpuStat(gpuStats []GpuStat) (GpuStat, bool) {
    if len(gpuStats) == 0 {
        return GpuStat{}, false
    }
    busiestGpuStat := gpuStats[0]
    for _, gpuStat := range gpuStats[1:] {
        if gpuStat.UtilizationPercent > busiestGpuStat.UtilizationPercent {
            busiestGpuStat = gpuStat
        }
    }
    return busiestGpuStat, true
}

// getMemoryPercent -1 si la tarjeta no informa de su memoria.
func (p *GpuStatsParser) getMemoryPercent(memoryUsedMib float64, memoryTotalMib float64) float64 {
    if memoryUsedMib < 0 || memoryTotalMib <= 0 {
        return enums.HostMetricLimitEnum.NOT_AVAILABLE
    }
    return p.metricValueRounder.GetRounded(memoryUsedMib / memoryTotalMib * enums.HostMetricLimitEnum.PERCENT)
}

func (p *GpuStatsParser) getNumberOrMinusOne(field string) float64 {
    number, err := strconv.ParseFloat(strings.TrimSpace(field), 64)
    if err != nil || number < 0 {
        return enums.HostMetricLimitEnum.NOT_AVAILABLE
    }
    return number
}
