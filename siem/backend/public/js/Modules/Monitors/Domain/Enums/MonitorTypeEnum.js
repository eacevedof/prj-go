/**
 * Tipos de monitor (recurso a vigilar) del contrato de la API. Los de metricas dan un valor cada interval_seconds y
 * admiten umbrales; los de lineas (carpeta, patron de log) mandan lineas en cada pasada del agente; connections muestrea
 * las conexiones de red cada interval_seconds y manda solo lo que abre o cierra (sin umbrales, solo Linux);
 * infra_versions hace inventario de las versiones de la infra del host (contenedores y servicios nativos, marcando lo
 * expuesto) cada interval_seconds (sin umbrales).
 */
export const MonitorTypeEnum = Object.freeze({
    CPU: "cpu",
    MEMORY: "memory",
    DISK: "disk",
    GPU: "gpu",
    NETWORK: "network",
    FOLDER: "folder",
    LOG_PATTERN: "log_pattern",
    CONNECTIONS: "connections",
    INFRA_VERSIONS: "infra_versions",
});

export const MONITOR_TYPES = Object.freeze(Object.values(MonitorTypeEnum));

export const METRIC_MONITOR_TYPES = Object.freeze([
    MonitorTypeEnum.CPU, MonitorTypeEnum.MEMORY, MonitorTypeEnum.DISK, MonitorTypeEnum.GPU, MonitorTypeEnum.NETWORK,
]);

// los que usan interval_seconds (las metricas, el muestreo de conexiones y el inventario); los de lineas van en cada pasada
export const INTERVAL_MONITOR_TYPES = Object.freeze([
    ...METRIC_MONITOR_TYPES, MonitorTypeEnum.CONNECTIONS, MonitorTypeEnum.INFRA_VERSIONS,
]);

// el valor de estos es un porcentaje (0-100); el de network, Mbit/s
export const PERCENT_MONITOR_TYPES = Object.freeze([
    MonitorTypeEnum.CPU, MonitorTypeEnum.MEMORY, MonitorTypeEnum.DISK, MonitorTypeEnum.GPU,
]);

export const MONITOR_TYPE_LABELS = Object.freeze({
    [MonitorTypeEnum.CPU]: "CPU (% de uso)",
    [MonitorTypeEnum.MEMORY]: "Memoria (% usada)",
    [MonitorTypeEnum.DISK]: "Disco (% usado de una ruta)",
    [MonitorTypeEnum.GPU]: "GPU (% de uso, nvidia-smi)",
    [MonitorTypeEnum.NETWORK]: "Red (entrada/salida, Mbit/s)",
    [MonitorTypeEnum.FOLDER]: "Carpeta (todas las líneas nuevas)",
    [MonitorTypeEnum.LOG_PATTERN]: "Patrón de log (solo las líneas que casan)",
    [MonitorTypeEnum.CONNECTIONS]: "Conexiones de red (abre/cierra por proceso, solo Linux)",
    [MonitorTypeEnum.INFRA_VERSIONS]: "Versiones de infra (contenedores y servicios, marcando lo expuesto)",
});

export const MONITOR_SEVERITIES = Object.freeze(["debug", "info", "warning", "error", "critical"]);

export const MonitorDefaultEnum = Object.freeze({
    INTERVAL_SECONDS: 60,
    INFRA_INTERVAL_MIN_SECONDS: 300,
    // por defecto de los tipos que no usan INTERVAL_SECONDS (lo aplica MonitorIntervalResolver): connections casi en
    // tiempo real (a donde se envia informacion y que proceso lo hace); el inventario de versiones cambia poco: cada
    // 6 h (minimo INFRA_INTERVAL_MIN_SECONDS)
    INTERVAL_SECONDS_BY_TYPE: Object.freeze({
        [MonitorTypeEnum.CONNECTIONS]: 30,
        [MonitorTypeEnum.INFRA_VERSIONS]: 21600,
    }),
    DISK_PATH: "/",
    FILE_PATTERN: "*",
});

// listas de connections (procesos y puertos a ignorar): las mismas reglas que MonitorFieldsValidator del backend
export const MonitorListLimitEnum = Object.freeze({
    SEPARATOR: ",",
    MAX_ITEMS: 50,
    PROCESS_NAME_MAX_LENGTH: 64,
    PORT_MIN: 1,
    PORT_MAX: 65535,
});
