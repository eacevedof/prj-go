package services

import (
    "errors"
    "strconv"
    "strings"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/hostmetrics/domain/enums"
)

// MemoryUsageCalculator memoria usada del host a partir de /proc/meminfo: MemTotal - MemAvailable (lo que el kernel
// estima que puede dar a un proceso nuevo sin tirar de swap: cuenta la cache liberable, como free -m en "available").
type MemoryUsageCalculator struct {
    metricValueRounder *MetricValueRounder
}

func MemoryUsageCalculatorGetInstance() *MemoryUsageCalculator {
    return &MemoryUsageCalculator{metricValueRounder: MetricValueRounderGetInstance()}
}

// GetMemoryBytes total y usada, en bytes. Sin MemAvailable (kernels < 3.14): MemFree + Buffers + Cached.
func (c *MemoryUsageCalculator) GetMemoryBytes(procMeminfoContent string) (float64, float64, error) {
    kibibytesByKey := map[string]float64{}
    for _, line := range strings.Split(procMeminfoContent, "\n") {
        key, rawValue, hasColon := strings.Cut(line, enums.ProcMeminfoEnum.KEY_SEPARATOR)
        fields := strings.Fields(rawValue)
        if !hasColon || len(fields) == 0 {
            continue
        }
        if kibibytes, err := strconv.ParseFloat(fields[0], 64); err == nil {
            kibibytesByKey[strings.TrimSpace(key)] = kibibytes
        }
    }

    total, hasTotal := kibibytesByKey[enums.ProcMeminfoEnum.MEM_TOTAL]
    if !hasTotal || total <= 0 {
        return 0, 0, errors.New(sharedservices.Tr(enums.HostMetricsMessageEnum.MEM_TOTAL_NOT_FOUND))
    }
    available, hasAvailable := kibibytesByKey[enums.ProcMeminfoEnum.MEM_AVAILABLE]
    if !hasAvailable {
        available = kibibytesByKey[enums.ProcMeminfoEnum.MEM_FREE] + kibibytesByKey[enums.ProcMeminfoEnum.BUFFERS] + kibibytesByKey[enums.ProcMeminfoEnum.CACHED]
    }
    used := total - available
    if used < 0 {
        used = 0
    }
    return total * enums.HostMetricLimitEnum.BYTES_PER_KIBIBYTE, used * enums.HostMetricLimitEnum.BYTES_PER_KIBIBYTE, nil
}

// GetUsedPercent 0 si total no es positivo.
func (c *MemoryUsageCalculator) GetUsedPercent(totalBytes float64, usedBytes float64) float64 {
    if totalBytes <= 0 {
        return 0
    }
    return c.metricValueRounder.GetRounded(usedBytes / totalBytes * enums.HostMetricLimitEnum.PERCENT)
}
