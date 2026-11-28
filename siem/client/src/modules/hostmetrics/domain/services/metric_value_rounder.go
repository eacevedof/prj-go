package services

import (
    "math"

    "siem-client/src/modules/hostmetrics/domain/enums"
)

// MetricValueRounder redondea los valores que viajan en las metricas del host (%, Mbit/s): 2 decimales son
// suficientes y el JSON no arrastra 15. Lo comparten los calculadores y el parser de nvidia-smi.
type MetricValueRounder struct{}

func MetricValueRounderGetInstance() *MetricValueRounder {
    return &MetricValueRounder{}
}

func (r *MetricValueRounder) GetRounded(value float64) float64 {
    return math.Round(value*enums.HostMetricLimitEnum.ROUNDING_FACTOR) / enums.HostMetricLimitEnum.ROUNDING_FACTOR
}
