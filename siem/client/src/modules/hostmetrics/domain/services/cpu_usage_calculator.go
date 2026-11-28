package services

import (
    "errors"
    "strconv"
    "strings"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/hostmetrics/domain/enums"
)

// CpuUsageCalculator % de cpu del host a partir de /proc/stat. La linea "cpu" lleva jiffies acumulados desde el
// arranque (user nice system idle iowait irq softirq steal guest guest_nice): el uso es lo que no fue idle ni iowait
// entre dos muestras, asi que hace falta la anterior.
type CpuUsageCalculator struct {
    metricValueRounder *MetricValueRounder
}

func CpuUsageCalculatorGetInstance() *CpuUsageCalculator {
    return &CpuUsageCalculator{metricValueRounder: MetricValueRounderGetInstance()}
}

// GetCpuTimes total e idle (idle + iowait) de la linea agregada "cpu". guest y guest_nice ya van dentro de user y
// nice: no se suman otra vez.
func (c *CpuUsageCalculator) GetCpuTimes(procStatContent string) (float64, float64, error) {
    for _, line := range strings.Split(procStatContent, "\n") {
        fields := strings.Fields(line)
        if len(fields) < enums.ProcStatEnum.MIN_FIELDS || fields[0] != enums.ProcStatEnum.CPU_LINE_NAME {
            continue
        }
        total, idle := 0.0, 0.0
        for index, field := range fields[1:] {
            if index >= enums.ProcStatEnum.JIFFIES_FIELDS {
                break
            }
            jiffies, err := strconv.ParseFloat(field, 64)
            if err != nil {
                return 0, 0, errors.New(sharedservices.Tr(enums.HostMetricsMessageEnum.CPU_LINE_IS_NOT_NUMERIC))
            }
            total += jiffies
            if index == enums.ProcStatEnum.IDLE_INDEX || index == enums.ProcStatEnum.IOWAIT_INDEX {
                idle += jiffies
            }
        }
        return total, idle, nil
    }
    return 0, 0, errors.New(sharedservices.Tr(enums.HostMetricsMessageEnum.CPU_LINE_NOT_FOUND))
}

// GetUsagePercent entre dos muestras; -1 si no se puede calcular (sin muestra anterior, o contadores que retroceden:
// reinicio del host).
func (c *CpuUsageCalculator) GetUsagePercent(previousTotal float64, previousIdle float64, total float64, idle float64) float64 {
    totalDelta := total - previousTotal
    idleDelta := idle - previousIdle
    if previousTotal <= 0 || totalDelta <= 0 || idleDelta < 0 || idleDelta > totalDelta {
        return enums.HostMetricLimitEnum.NOT_AVAILABLE
    }
    return c.metricValueRounder.GetRounded((totalDelta - idleDelta) / totalDelta * enums.HostMetricLimitEnum.PERCENT)
}

// GetLoadAverages 1, 5 y 15 minutos de /proc/loadavg ("0.52 0.40 0.31 1/234 5678"); false si no tiene ese formato.
func (c *CpuUsageCalculator) GetLoadAverages(procLoadavgContent string) ([3]float64, bool) {
    loadAverages := [3]float64{}
    fields := strings.Fields(procLoadavgContent)
    if len(fields) < 3 {
        return loadAverages, false
    }
    for index := range loadAverages {
        loadAverage, err := strconv.ParseFloat(fields[index], 64)
        if err != nil {
            return [3]float64{}, false
        }
        loadAverages[index] = loadAverage
    }
    return loadAverages, true
}
