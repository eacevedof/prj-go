package services

import (
    "fmt"

    "siem-client/src/modules/hostmetrics/domain/enums"
    "siem-client/src/modules/hostmetrics/domain/entities"
)

// HostMetricSampleBuilder de las medidas crudas de cada tipo a la muestra que viaja: el value que el backend compara
// con los umbrales, un mensaje legible para la tabla de eventos y los datos sueltos del tipo.
type HostMetricSampleBuilder struct{}

func HostMetricSampleBuilderGetInstance() *HostMetricSampleBuilder {
    return &HostMetricSampleBuilder{}
}

// GetCpuSample "cpu 12.3% used" (sin la carga: /proc/loadavg no se ha podido leer).
func (b *HostMetricSampleBuilder) GetCpuSample(usagePercent float64) *entities.HostMetricSampleEntity {
    return entities.HostMetricSampleEntityFromPrimitives(
        usagePercent, enums.MetricUnitEnum.PERCENT, fmt.Sprintf(enums.HostMetricFormatEnum.CPU_SAMPLE, usagePercent), map[string]any{},
    )
}

// GetCpuSampleWithLoadAverages "cpu 12.3% used (load 0.52 0.40 0.31)": la de GetCpuSample mas la carga de 1, 5 y 15
// minutos.
func (b *HostMetricSampleBuilder) GetCpuSampleWithLoadAverages(usagePercent float64, loadAverages [3]float64) *entities.HostMetricSampleEntity {
    return entities.HostMetricSampleEntityFromPrimitives(
        usagePercent,
        enums.MetricUnitEnum.PERCENT,
        b.GetCpuSample(usagePercent).GetMessage()+fmt.Sprintf(enums.HostMetricFormatEnum.LOAD_AVERAGES_SUFFIX, loadAverages[0], loadAverages[1], loadAverages[2]),
        map[string]any{
            enums.HostMetricAttributeEnum.LOAD_1M:  loadAverages[0],
            enums.HostMetricAttributeEnum.LOAD_5M:  loadAverages[1],
            enums.HostMetricAttributeEnum.LOAD_15M: loadAverages[2],
        },
    )
}

// GetMemorySample "memory 63.1% used (4.8 GiB of 7.7 GiB)".
func (b *HostMetricSampleBuilder) GetMemorySample(usedPercent float64, usedBytes float64, totalBytes float64) *entities.HostMetricSampleEntity {
    return entities.HostMetricSampleEntityFromPrimitives(
        usedPercent, enums.MetricUnitEnum.PERCENT,
        fmt.Sprintf(enums.HostMetricFormatEnum.MEMORY_SAMPLE, usedPercent, b.getBytesLabel(usedBytes), b.getBytesLabel(totalBytes)),
        map[string]any{
            enums.HostMetricAttributeEnum.USED_BYTES:  int64(usedBytes),
            enums.HostMetricAttributeEnum.TOTAL_BYTES: int64(totalBytes),
        },
    )
}

// GetDiskSample "disk / 81.2% used (162.4 GiB of 200.0 GiB)".
func (b *HostMetricSampleBuilder) GetDiskSample(path string, usedPercent float64, usedBytes float64, totalBytes float64) *entities.HostMetricSampleEntity {
    return entities.HostMetricSampleEntityFromPrimitives(
        usedPercent, enums.MetricUnitEnum.PERCENT,
        fmt.Sprintf(enums.HostMetricFormatEnum.DISK_SAMPLE, path, usedPercent, b.getBytesLabel(usedBytes), b.getBytesLabel(totalBytes)),
        map[string]any{
            enums.HostMetricAttributeEnum.PATH:        path,
            enums.HostMetricAttributeEnum.USED_BYTES:  int64(usedBytes),
            enums.HostMetricAttributeEnum.TOTAL_BYTES: int64(totalBytes),
        },
    )
}

// GetNetworkSample value = max(rx, tx) en Mbit/s. "network eth0 rx 1.20 Mbit/s tx 0.30 Mbit/s" ("all" = todas menos lo).
func (b *HostMetricSampleBuilder) GetNetworkSample(interfaceName string, rxMbit float64, txMbit float64) *entities.HostMetricSampleEntity {
    interfaceLabel := interfaceName
    if interfaceLabel == "" {
        interfaceLabel = enums.HostMetricFormatEnum.ALL_INTERFACES
    }
    return entities.HostMetricSampleEntityFromPrimitives(
        max(rxMbit, txMbit), enums.MetricUnitEnum.MBIT_PER_SECOND,
        fmt.Sprintf(enums.HostMetricFormatEnum.NETWORK_SAMPLE, interfaceLabel, rxMbit, txMbit),
        map[string]any{
            enums.HostMetricAttributeEnum.INTERFACE: interfaceName,
            enums.HostMetricAttributeEnum.RX_MBIT:   rxMbit,
            enums.HostMetricAttributeEnum.TX_MBIT:   txMbit,
        },
    )
}

// GetGpuSample value = % de uso de la GPU mas cargada. "gpu NVIDIA RTX 4090 45.0% used · memory 12.3% · 61 °C".
func (b *HostMetricSampleBuilder) GetGpuSample(busiestGpuStat GpuStat, gpuCount int) *entities.HostMetricSampleEntity {
    attributes := map[string]any{
        enums.HostMetricAttributeEnum.GPU_NAME:  busiestGpuStat.Name,
        enums.HostMetricAttributeEnum.GPU_COUNT: gpuCount,
    }
    message := fmt.Sprintf(enums.HostMetricFormatEnum.GPU_SAMPLE, busiestGpuStat.Name, busiestGpuStat.UtilizationPercent)
    if memoryPercent := busiestGpuStat.MemoryPercent; memoryPercent >= 0 {
        attributes[enums.HostMetricAttributeEnum.GPU_MEMORY_PERCENT] = memoryPercent
        message += fmt.Sprintf(enums.HostMetricFormatEnum.GPU_MEMORY_SUFFIX, memoryPercent)
    }
    if busiestGpuStat.TemperatureCelsius >= 0 {
        attributes[enums.HostMetricAttributeEnum.GPU_TEMPERATURE] = busiestGpuStat.TemperatureCelsius
        message += fmt.Sprintf(enums.HostMetricFormatEnum.GPU_TEMPERATURE_SUFFIX, busiestGpuStat.TemperatureCelsius)
    }
    return entities.HostMetricSampleEntityFromPrimitives(busiestGpuStat.UtilizationPercent, enums.MetricUnitEnum.PERCENT, message, attributes)
}

// getBytesLabel en binario: 512 B, 1.5 KiB, 256.0 MiB, 7.7 GiB.
func (b *HostMetricSampleBuilder) getBytesLabel(bytes float64) string {
    units := enums.HostMetricFormatEnum.BYTE_UNITS
    unitIndex := 0
    for bytes >= enums.HostMetricLimitEnum.BYTES_PER_KIBIBYTE && unitIndex < len(units)-1 {
        bytes /= enums.HostMetricLimitEnum.BYTES_PER_KIBIBYTE
        unitIndex++
    }
    if unitIndex == 0 {
        return fmt.Sprintf(enums.HostMetricFormatEnum.BYTES, bytes)
    }
    return fmt.Sprintf(enums.HostMetricFormatEnum.BYTES_WITH_UNIT, bytes, units[unitIndex])
}
