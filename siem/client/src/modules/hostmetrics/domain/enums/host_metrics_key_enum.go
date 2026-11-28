package enums

// HostMetricEventTypeEnum el tipo de evento de una metrica del host (EventTypeEnum.HOST_METRIC de siem-backend: mismo
// valor).
var HostMetricEventTypeEnum = struct {
    HOST_METRIC string
}{
    HOST_METRIC: "host_metric",
}

// HostMetricAttributeEnum claves de attributes de un evento host_metric. monitor_uuid, value e is_unavailable las
// usa el backend para decidir la gravedad (con los umbrales del monitor); el resto son datos propios de cada tipo.
var HostMetricAttributeEnum = struct {
    MONITOR_UUID   string
    MONITOR_TYPE   string
    VALUE          string
    UNIT           string
    IS_UNAVAILABLE string

    // cpu
    LOAD_1M  string
    LOAD_5M  string
    LOAD_15M string

    // memory, disk
    USED_BYTES  string
    TOTAL_BYTES string
    PATH        string

    // network
    INTERFACE string
    RX_MBIT   string
    TX_MBIT   string

    // gpu
    GPU_NAME           string
    GPU_MEMORY_PERCENT string
    GPU_TEMPERATURE    string
    GPU_COUNT          string
}{
    MONITOR_UUID:   "monitor_uuid",
    MONITOR_TYPE:   "monitor_type",
    VALUE:          "value",
    UNIT:           "unit",
    IS_UNAVAILABLE: "is_unavailable",

    LOAD_1M:  "load_1m",
    LOAD_5M:  "load_5m",
    LOAD_15M: "load_15m",

    USED_BYTES:  "used_bytes",
    TOTAL_BYTES: "total_bytes",
    PATH:        "path",

    INTERFACE: "interface",
    RX_MBIT:   "rx_mbit",
    TX_MBIT:   "tx_mbit",

    GPU_NAME:           "gpu_name",
    GPU_MEMORY_PERCENT: "gpu_memory_percent",
    GPU_TEMPERATURE:    "gpu_temperature",
    GPU_COUNT:          "gpu_count",
}

// MetricUnitEnum la unidad de value.
var MetricUnitEnum = struct {
    PERCENT         string
    MBIT_PER_SECOND string
}{
    PERCENT:         "percent",
    MBIT_PER_SECOND: "mbit_per_second",
}

// HostMetricsStateEnum state/host-metrics.json: por monitor, cuando se muestreo, si ya se aviso de que no esta
// disponible y los contadores de la muestra anterior (cpu y red se calculan por diferencia).
var HostMetricsStateEnum = struct {
    STATE_FILE string

    MONITORS       string
    LAST_RUN_UNIX  string
    IS_UNAVAILABLE string
    CPU_TOTAL      string
    CPU_IDLE       string
    NET_RX_BYTES   string
    NET_TX_BYTES   string
    NET_AT_MS      string
}{
    STATE_FILE: "host-metrics.json",

    MONITORS:       "monitors",
    LAST_RUN_UNIX:  "last_run_unix",
    IS_UNAVAILABLE: "is_unavailable",
    CPU_TOTAL:      "cpu_total",
    CPU_IDLE:       "cpu_idle",
    NET_RX_BYTES:   "net_rx_bytes",
    NET_TX_BYTES:   "net_tx_bytes",
    NET_AT_MS:      "net_at_ms",
}

// HostMetricsMessageEnum motivos por los que una metrica no esta disponible (van en el mensaje del evento) y los
// errores de los calculadores y repositorios que los explican. {0}... los rellena sharedservices.Tr.
var HostMetricsMessageEnum = struct {
    // {0} tipo de monitor · {1} motivo
    X_NOT_AVAILABLE_X          string
    OS_X_IS_NOT_SUPPORTED      string
    CANNOT_READ_X              string
    X_HAS_AN_UNEXPECTED_FORMAT string
    PATH_X_NOT_AVAILABLE_X     string
    INTERFACE_X_NOT_FOUND      string
    NVIDIA_SMI_NOT_AVAILABLE_X string
    // detalle de PATH_X_NOT_AVAILABLE_X, INTERFACE_X_NOT_FOUND y NVIDIA_SMI_NOT_AVAILABLE_X
    EMPTY_FILESYSTEM string
    ANY_INTERFACE    string
    NO_GPU_IN_OUTPUT string
    // errores de lectura (CpuUsageCalculator, MemoryUsageCalculator, DiskUsageReaderSyscallRepository,
    // GpuStatsReaderShellRepository)
    CPU_LINE_IS_NOT_NUMERIC       string
    CPU_LINE_NOT_FOUND            string
    MEM_TOTAL_NOT_FOUND           string
    DISK_USAGE_NOT_SUPPORTED_ON_X string
    TIMEOUT                       string
    EXIT_CODE_X                   string
}{
    X_NOT_AVAILABLE_X:          "{0} not available: {1}",
    OS_X_IS_NOT_SUPPORTED:      "host metrics are not supported on {0} (linux only)",
    CANNOT_READ_X:              "cannot read {0}",
    X_HAS_AN_UNEXPECTED_FORMAT: "{0} has an unexpected format",
    PATH_X_NOT_AVAILABLE_X:     "path {0} not available: {1}",
    INTERFACE_X_NOT_FOUND:      "network interface {0} not found",
    NVIDIA_SMI_NOT_AVAILABLE_X: "nvidia-smi not available: {0}",
    EMPTY_FILESYSTEM:           "empty filesystem",
    ANY_INTERFACE:              "(any)",
    NO_GPU_IN_OUTPUT:           "no gpu in its output",

    CPU_LINE_IS_NOT_NUMERIC:       "cpu line is not numeric",
    CPU_LINE_NOT_FOUND:            "cpu line not found",
    MEM_TOTAL_NOT_FOUND:           "MemTotal not found",
    DISK_USAGE_NOT_SUPPORTED_ON_X: "disk usage is not supported on {0}",
    TIMEOUT:                       "timeout",
    EXIT_CODE_X:                   "exit code {0}",
}

// HostMetricsCommandOptionEnum opciones de ./console metrics-collect.
var HostMetricsCommandOptionEnum = struct {
    // --force=1: muestrea todos los monitores ya, toque o no
    FORCE string
}{
    FORCE: "force",
}

// HostMetricsPathEnum los ficheros de /proc que se leen y el path del monitor de disco si no dice otro.
var HostMetricsPathEnum = struct {
    PROC_STAT         string
    PROC_MEMINFO      string
    PROC_NET_DEV      string
    PROC_LOADAVG      string
    DEFAULT_DISK_PATH string
}{
    PROC_STAT:         "/proc/stat",
    PROC_MEMINFO:      "/proc/meminfo",
    PROC_NET_DEV:      "/proc/net/dev",
    PROC_LOADAVG:      "/proc/loadavg",
    DEFAULT_DISK_PATH: "/",
}

// ProcStatEnum la linea agregada "cpu" de /proc/stat: nombre + jiffies (user nice system idle iowait irq softirq
// steal guest guest_nice). guest y guest_nice ya van dentro de user y nice: solo se suman los 8 primeros.
var ProcStatEnum = struct {
    CPU_LINE_NAME  string
    MIN_FIELDS     int
    JIFFIES_FIELDS int
    IDLE_INDEX     int
    IOWAIT_INDEX   int
}{
    CPU_LINE_NAME:  "cpu",
    MIN_FIELDS:     5,
    JIFFIES_FIELDS: 8,
    IDLE_INDEX:     3,
    IOWAIT_INDEX:   4,
}

// ProcMeminfoEnum claves de /proc/meminfo ("MemTotal:  16314424 kB"), en KiB.
var ProcMeminfoEnum = struct {
    KEY_SEPARATOR string
    MEM_TOTAL     string
    MEM_AVAILABLE string
    MEM_FREE      string
    BUFFERS       string
    CACHED        string
}{
    KEY_SEPARATOR: ":",
    MEM_TOTAL:     "MemTotal",
    MEM_AVAILABLE: "MemAvailable",
    MEM_FREE:      "MemFree",
    BUFFERS:       "Buffers",
    CACHED:        "Cached",
}

// ProcNetDevEnum cada linea de /proc/net/dev: "eth0:" + 16 contadores (0 = rx_bytes, 8 = tx_bytes). Las dos lineas de
// cabecera no tienen ":" + numeros.
var ProcNetDevEnum = struct {
    NAME_SEPARATOR     string
    LOOPBACK_INTERFACE string
    MIN_FIELDS         int
    RX_BYTES_INDEX     int
    TX_BYTES_INDEX     int
}{
    NAME_SEPARATOR:     ":",
    LOOPBACK_INTERFACE: "lo",
    MIN_FIELDS:         9,
    RX_BYTES_INDEX:     0,
    TX_BYTES_INDEX:     8,
}

// NvidiaSmiEnum la consulta a nvidia-smi y su salida: una linea csv por GPU con los 5 campos de la consulta, en orden.
var NvidiaSmiEnum = struct {
    COMMAND              string
    TIMEOUT_SECONDS      int
    ERROR_MAX_CHARACTERS int
    FIELD_SEPARATOR      string
    FIELDS               int
    NAME_INDEX           int
    UTILIZATION_INDEX    int
    MEMORY_USED_INDEX    int
    MEMORY_TOTAL_INDEX   int
    TEMPERATURE_INDEX    int
}{
    COMMAND:              "nvidia-smi --query-gpu=name,utilization.gpu,memory.used,memory.total,temperature.gpu --format=csv,noheader,nounits",
    TIMEOUT_SECONDS:      10,
    ERROR_MAX_CHARACTERS: 200,
    FIELD_SEPARATOR:      ",",
    FIELDS:               5,
    NAME_INDEX:           0,
    UTILIZATION_INDEX:    1,
    MEMORY_USED_INDEX:    2,
    MEMORY_TOTAL_INDEX:   3,
    TEMPERATURE_INDEX:    4,
}

// HostMetricLimitEnum factores de conversion y redondeo de las medidas.
//   - NOT_AVAILABLE: valor que no se puede calcular (sin muestra anterior, contador que retrocede, dato "[N/A]").
var HostMetricLimitEnum = struct {
    PERCENT            float64
    ROUNDING_FACTOR    float64
    BYTES_PER_KIBIBYTE float64
    BITS_PER_BYTE      float64
    BITS_PER_MEGABIT   float64
    MS_PER_SECOND      float64
    NOT_AVAILABLE      float64
}{
    PERCENT:            100,
    ROUNDING_FACTOR:    100,
    BYTES_PER_KIBIBYTE: 1024,
    BITS_PER_BYTE:      8,
    BITS_PER_MEGABIT:   1_000_000,
    MS_PER_SECOND:      1000,
    NOT_AVAILABLE:      -1,
}

// HostMetricFormatEnum los mensajes legibles de cada muestra (fmt):
//
//   cpu 12.3% used (load 0.52 0.40 0.31)
//   memory 63.1% used (4.8 GiB of 7.7 GiB)
//   disk / 81.2% used (162.4 GiB of 200.0 GiB)
//   network eth0 rx 1.20 Mbit/s tx 0.30 Mbit/s      ("all" = todas las interfaces menos lo)
//   gpu NVIDIA RTX 4090 45.0% used · memory 12.3% · 61 °C
var HostMetricFormatEnum = struct {
    CPU_SAMPLE             string
    LOAD_AVERAGES_SUFFIX   string
    MEMORY_SAMPLE          string
    DISK_SAMPLE            string
    NETWORK_SAMPLE         string
    ALL_INTERFACES         string
    GPU_SAMPLE             string
    GPU_MEMORY_SUFFIX      string
    GPU_TEMPERATURE_SUFFIX string
    BYTES                  string
    BYTES_WITH_UNIT        string
    BYTE_UNITS             []string
}{
    CPU_SAMPLE:             "cpu %.1f%% used",
    LOAD_AVERAGES_SUFFIX:   " (load %.2f %.2f %.2f)",
    MEMORY_SAMPLE:          "memory %.1f%% used (%s of %s)",
    DISK_SAMPLE:            "disk %s %.1f%% used (%s of %s)",
    NETWORK_SAMPLE:         "network %s rx %.2f Mbit/s tx %.2f Mbit/s",
    ALL_INTERFACES:         "all",
    GPU_SAMPLE:             "gpu %s %.1f%% used",
    GPU_MEMORY_SUFFIX:      " · memory %.1f%%",
    GPU_TEMPERATURE_SUFFIX: " · %.0f °C",
    BYTES:                  "%.0f B",
    BYTES_WITH_UNIT:        "%.1f %s",
    BYTE_UNITS:             []string{"B", "KiB", "MiB", "GiB", "TiB"},
}
