package services

import (
    "strconv"
    "strings"

    "siem-client/src/modules/hostmetrics/domain/enums"
)

// NetworkRateCalculator trafico de red del host a partir de /proc/net/dev. Cada linea ("eth0: rx_bytes rx_packets ...
// 8 campos de rx ... tx_bytes ...") lleva bytes acumulados desde el arranque: la velocidad es la diferencia entre dos
// muestras partida por el tiempo entre ellas.
type NetworkRateCalculator struct {
    metricValueRounder *MetricValueRounder
}

func NetworkRateCalculatorGetInstance() *NetworkRateCalculator {
    return &NetworkRateCalculator{metricValueRounder: MetricValueRounderGetInstance()}
}

// GetInterfaceBytes bytes recibidos y enviados de una interfaz; con interfaceName vacio, la suma de todas menos lo.
// false si la interfaz pedida no existe (o si no hay ninguna que sumar).
func (c *NetworkRateCalculator) GetInterfaceBytes(procNetDevContent string, interfaceName string) (float64, float64, bool) {
    rxBytes, txBytes := 0.0, 0.0
    isFound := false
    for _, line := range strings.Split(procNetDevContent, "\n") {
        name, counters, hasColon := strings.Cut(line, enums.ProcNetDevEnum.NAME_SEPARATOR)
        name = strings.TrimSpace(name)
        fields := strings.Fields(counters)
        if !hasColon || len(fields) < enums.ProcNetDevEnum.MIN_FIELDS {
            continue
        }
        if interfaceName == "" && name == enums.ProcNetDevEnum.LOOPBACK_INTERFACE {
            continue
        }
        if interfaceName != "" && name != interfaceName {
            continue
        }
        lineRxBytes, rxErr := strconv.ParseFloat(fields[enums.ProcNetDevEnum.RX_BYTES_INDEX], 64)
        lineTxBytes, txErr := strconv.ParseFloat(fields[enums.ProcNetDevEnum.TX_BYTES_INDEX], 64)
        if rxErr != nil || txErr != nil {
            continue
        }
        rxBytes += lineRxBytes
        txBytes += lineTxBytes
        isFound = true
    }
    return rxBytes, txBytes, isFound
}

// GetMbitPerSecond de dos contadores de bytes y los milisegundos entre ellos; -1 si no se puede calcular (sin
// intervalo, o contador que retrocede: reinicio del host o de la interfaz).
func (c *NetworkRateCalculator) GetMbitPerSecond(previousBytes float64, bytes float64, elapsedMs float64) float64 {
    if elapsedMs <= 0 || bytes < previousBytes {
        return enums.HostMetricLimitEnum.NOT_AVAILABLE
    }
    return c.metricValueRounder.GetRounded((bytes - previousBytes) * enums.HostMetricLimitEnum.BITS_PER_BYTE / enums.HostMetricLimitEnum.BITS_PER_MEGABIT / (elapsedMs / enums.HostMetricLimitEnum.MS_PER_SECOND))
}
