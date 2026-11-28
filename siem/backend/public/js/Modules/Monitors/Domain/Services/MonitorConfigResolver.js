import { MonitorsKeyEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsKeyEnum.js";
import {
    METRIC_MONITOR_TYPES, MonitorDefaultEnum, MonitorListLimitEnum, MonitorTypeEnum,
} from "/js/Modules/Monitors/Domain/Enums/MonitorTypeEnum.js";

const PORT_PATTERN = /^\d+$/;
const DECIMAL_COMMA = ",";
const DECIMAL_POINT = ".";

/**
 * De los campos del formulario (primitivos de CreateMonitorDto / UpdateMonitorDto) al monitor con el contrato de la
 * API: la config propia de su tipo (con sus valores por defecto), el intervalo tal cual se escribio (null = vacio: el
 * de por defecto de su tipo lo decide MonitorIntervalResolver) y los umbrales (vacio = null = sin umbral; NaN si no era
 * un numero, para que MonitorValidator lo rechace). Los monitores de lineas no llevan umbrales. Funcion pura.
 */
export class MonitorConfigResolver {

    /**
     * @returns {MonitorConfigResolver}
     */
    static getInstance() {
        return new MonitorConfigResolver();
    }

    /**
     * @param {string} rawInterval lo escrito
     * @returns {number|null} null = vacio; NaN si no era un numero
     */
    getWrittenIntervalSeconds(rawInterval) {
        const writtenInterval = String(rawInterval ?? "").trim();
        return writtenInterval === "" ? null : Number(writtenInterval);
    }

    /**
     * @param {string} monitorType
     * @param {string} rawThreshold lo escrito ("85", "85,5"; vacio = sin umbral)
     * @returns {number|null} null = sin umbral (o un tipo sin umbrales); NaN si no era un numero
     */
    getThreshold(monitorType, rawThreshold) {
        if (!METRIC_MONITOR_TYPES.includes(monitorType)) return null;
        const writtenThreshold = String(rawThreshold ?? "").trim().replace(DECIMAL_COMMA, DECIMAL_POINT);
        return writtenThreshold === "" ? null : Number(writtenThreshold);
    }

    /**
     * @param {string} monitorType
     * @param {{path: string, pattern: string, isRecursive: boolean, interface: string, match: string, severity: string,
     *     isLoopbackIncluded: boolean, ignoreProcesses: string, ignorePorts: string, isDockerIncluded: boolean,
     *     isNativeIncluded: boolean}} configFields los campos de config del formulario
     * @returns {Object} la config de la API (claves snake_case) para ese tipo
     */
    getConfig(monitorType, configFields) {
        const path = configFields.path;
        const pattern = configFields.pattern || MonitorDefaultEnum.FILE_PATTERN;
        switch (monitorType) {
            case MonitorTypeEnum.DISK:
                return { [MonitorsKeyEnum.PATH]: path || MonitorDefaultEnum.DISK_PATH };
            case MonitorTypeEnum.NETWORK:
                return { [MonitorsKeyEnum.INTERFACE]: configFields.interface };
            case MonitorTypeEnum.FOLDER:
                return { [MonitorsKeyEnum.PATH]: path, [MonitorsKeyEnum.PATTERN]: pattern, [MonitorsKeyEnum.IS_RECURSIVE]: configFields.isRecursive };
            case MonitorTypeEnum.LOG_PATTERN:
                return {
                    [MonitorsKeyEnum.PATH]: path,
                    [MonitorsKeyEnum.PATTERN]: pattern,
                    [MonitorsKeyEnum.IS_RECURSIVE]: configFields.isRecursive,
                    [MonitorsKeyEnum.MATCH]: configFields.match,
                    [MonitorsKeyEnum.SEVERITY]: configFields.severity,
                };
            case MonitorTypeEnum.CONNECTIONS:
                return {
                    [MonitorsKeyEnum.IS_LOOPBACK_INCLUDED]: configFields.isLoopbackIncluded,
                    [MonitorsKeyEnum.IGNORE_PROCESSES]: this.#getListItems(configFields.ignoreProcesses),
                    [MonitorsKeyEnum.IGNORE_PORTS]: this.#getPorts(configFields.ignorePorts),
                };
            case MonitorTypeEnum.INFRA_VERSIONS:
                return {
                    [MonitorsKeyEnum.IS_DOCKER_INCLUDED]: configFields.isDockerIncluded,
                    [MonitorsKeyEnum.IS_NATIVE_INCLUDED]: configFields.isNativeIncluded,
                };
            default:
                return {};
        }
    }

    /**
     * "sshd, nginx" → ["sshd", "nginx"]: recortados y sin vacios.
     */
    #getListItems(rawList) {
        return String(rawList ?? "").split(MonitorListLimitEnum.SEPARATOR)
            .map((item) => item.trim())
            .filter((item) => item !== "");
    }

    /**
     * Los que son un entero van como numero; lo demas, tal cual, para que el validador lo rechace.
     */
    #getPorts(rawPorts) {
        return this.#getListItems(rawPorts).map((port) => (PORT_PATTERN.test(port) ? Number(port) : port));
    }
}
