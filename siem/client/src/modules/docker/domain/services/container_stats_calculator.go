package services

import (
    "math"

    "siem-client/src/modules/docker/domain/enums"
    "siem-client/src/modules/docker/domain/entities"
)

// ContainerStatsCalculator de la respuesta de GET /containers/{id}/stats?stream=false&one-shot=true (ya decodificada)
// a una muestra de recursos. one-shot no trae la medida anterior de cpu, asi que el % de cpu se calcula contra la
// muestra que guardo el agente en la pasada anterior (como hace docker stats con precpu_stats).
type ContainerStatsCalculator struct{}

func ContainerStatsCalculatorGetInstance() *ContainerStatsCalculator {
    return &ContainerStatsCalculator{}
}

// GetContainerStatsEntity previousCpuTotal y previousSystemTotal a 0 = no hay muestra anterior (cpu desconocida).
func (c *ContainerStatsCalculator) GetContainerStatsEntity(rawStats map[string]any, previousCpuTotal float64, previousSystemTotal float64) *entities.ContainerStatsEntity {
    cpuStats := c.getMap(rawStats, enums.DockerStatsKeyEnum.CPU_STATS)
    cpuTotal := c.getNumber(c.getMap(cpuStats, enums.DockerStatsKeyEnum.CPU_USAGE), enums.DockerStatsKeyEnum.TOTAL_USAGE)
    systemTotal := c.getNumber(cpuStats, enums.DockerStatsKeyEnum.SYSTEM_CPU_USAGE)

    cpuPercent := enums.DockerLimitEnum.UNKNOWN_CPU_PERCENT
    cpuDelta := cpuTotal - previousCpuTotal
    systemDelta := systemTotal - previousSystemTotal
    if previousSystemTotal > 0 && systemDelta > 0 && cpuDelta >= 0 {
        cpuPercent = c.getRounded(cpuDelta / systemDelta * c.getOnlineCpus(cpuStats) * enums.DockerLimitEnum.PERCENT)
    }

    memoryStats := c.getMap(rawStats, enums.DockerStatsKeyEnum.MEMORY_STATS)
    memoryUsageBytes := c.getMemoryUsageBytes(memoryStats)
    memoryLimitBytes := c.getNumber(memoryStats, enums.DockerStatsKeyEnum.LIMIT)
    memoryPercent := 0.0
    if memoryLimitBytes > 0 {
        memoryPercent = c.getRounded(memoryUsageBytes / memoryLimitBytes * enums.DockerLimitEnum.PERCENT)
    }

    netRxBytes, netTxBytes := 0.0, 0.0
    for _, rawNetwork := range c.getMap(rawStats, enums.DockerStatsKeyEnum.NETWORKS) {
        network, _ := rawNetwork.(map[string]any)
        netRxBytes += c.getNumber(network, enums.DockerStatsKeyEnum.RX_BYTES)
        netTxBytes += c.getNumber(network, enums.DockerStatsKeyEnum.TX_BYTES)
    }

    return entities.ContainerStatsEntityFromPrimitives(map[string]float64{
        "cpuPercent":       cpuPercent,
        "memoryUsageBytes": memoryUsageBytes,
        "memoryLimitBytes": memoryLimitBytes,
        "memoryPercent":    memoryPercent,
        "netRxBytes":       netRxBytes,
        "netTxBytes":       netTxBytes,
        "cpuTotal":         cpuTotal,
        "systemTotal":      systemTotal,
    })
}

// getOnlineCpus online_cpus; en daemons antiguos, el numero de cpus de percpu_usage; si no, 1.
func (c *ContainerStatsCalculator) getOnlineCpus(cpuStats map[string]any) float64 {
    if onlineCpus := c.getNumber(cpuStats, enums.DockerStatsKeyEnum.ONLINE_CPUS); onlineCpus > 0 {
        return onlineCpus
    }
    if perCpuUsage, isList := c.getMap(cpuStats, enums.DockerStatsKeyEnum.CPU_USAGE)[enums.DockerStatsKeyEnum.PERCPU_USAGE].([]any); isList && len(perCpuUsage) > 0 {
        return float64(len(perCpuUsage))
    }
    return enums.DockerLimitEnum.DEFAULT_ONLINE_CPUS
}

// getMemoryUsageBytes como docker stats: el uso menos la cache de ficheros inactiva (cgroup v2: inactive_file;
// v1: total_inactive_file), que el kernel libera si hace falta.
func (c *ContainerStatsCalculator) getMemoryUsageBytes(memoryStats map[string]any) float64 {
    usage := c.getNumber(memoryStats, enums.DockerStatsKeyEnum.USAGE)
    detailedStats := c.getMap(memoryStats, enums.DockerStatsKeyEnum.STATS)
    inactiveFile := c.getNumber(detailedStats, enums.DockerStatsKeyEnum.INACTIVE_FILE)
    if inactiveFile == 0 {
        inactiveFile = c.getNumber(detailedStats, enums.DockerStatsKeyEnum.TOTAL_INACTIVE_FILE)
    }
    if inactiveFile > 0 && inactiveFile < usage {
        return usage - inactiveFile
    }
    return usage
}

func (c *ContainerStatsCalculator) getMap(primitives map[string]any, key string) map[string]any {
    value, _ := primitives[key].(map[string]any)
    return value
}

func (c *ContainerStatsCalculator) getNumber(primitives map[string]any, key string) float64 {
    value, _ := primitives[key].(float64)
    return value
}

// getRounded 2 decimales: suficiente para un %, y el JSON no arrastra 15 decimales.
func (c *ContainerStatsCalculator) getRounded(value float64) float64 {
    return math.Round(value*enums.DockerLimitEnum.ROUNDING_FACTOR) / enums.DockerLimitEnum.ROUNDING_FACTOR
}
