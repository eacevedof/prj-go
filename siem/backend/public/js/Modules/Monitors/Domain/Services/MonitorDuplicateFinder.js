import { MonitorDuplicateReasonEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorDuplicateReasonEnum.js";
import { MonitorsKeyEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsKeyEnum.js";
import { MonitorDefaultEnum, MonitorTypeEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorTypeEnum.js";

const WINDOWS_PATH_PATTERN = /^[A-Za-z]:[\\/]/;
const TRAILING_SEPARATOR_PATTERN = /[\\/]$/;
const UNIX_ROOT_LENGTH = 1;
// "C:\"
const WINDOWS_ROOT_LENGTH = 3;
const RESOURCE_KEY_SEPARATOR = "|";

/**
 * El monitor del proyecto con el que chocaria uno nuevo o editado, para avisar en el modal antes de enviarlo:
 * 1) mismo nombre (sin distinguir mayusculas: unico por proyecto) o 2) mismo recurso en un agente que tambien lo
 * aplicaria. Recurso: cpu, memoria, gpu, conexiones e inventario de versiones, el tipo (uno por agente) · disco, la ruta · red, la interfaz · carpeta,
 * ruta + glob · log, ruta + glob + regex. Un monitor de "todos" (agent_uuid vacio) choca con cualquiera del proyecto;
 * uno de un agente, con los de ese agente y con los de todos. Gemelo del backend: MonitorResourceKeyer.go (409); si
 * cambia una regla alli, cambia aqui.
 */
export class MonitorDuplicateFinder {

    /**
     * @returns {MonitorDuplicateFinder}
     */
    static getInstance() {
        return new MonitorDuplicateFinder();
    }

    /**
     * @param {Object[]} monitors los del proyecto, tal cual los da la API (snake_case, config{})
     * @param {{monitorUuid: string, monitorType: string, monitorName: string, agentUuid: string, config: Object}} candidate
     *     monitorUuid vacio en el alta; al editar, el propio monitor no cuenta
     * @returns {{monitor: Object, reason: string}|null}
     */
    getDuplicate(monitors, candidate) {
        const otherMonitors = monitors.filter((monitor) => monitor[MonitorsKeyEnum.MONITOR_UUID] !== candidate.monitorUuid);
        const candidateName = candidate.monitorName.trim().toLowerCase();
        const sameNameMonitor = otherMonitors.find((monitor) => String(monitor[MonitorsKeyEnum.MONITOR_NAME]).toLowerCase() === candidateName);
        if (candidateName !== "" && sameNameMonitor) {
            return { monitor: sameNameMonitor, reason: MonitorDuplicateReasonEnum.NAME };
        }

        const resourceKey = this.getResourceKey(candidate.monitorType, candidate.config);
        const sameResourceMonitor = otherMonitors.find((monitor) => monitor[MonitorsKeyEnum.MONITOR_TYPE] === candidate.monitorType
            && this.#isSameScope(candidate.agentUuid, monitor[MonitorsKeyEnum.AGENT_UUID] ?? "")
            && this.getResourceKey(monitor[MonitorsKeyEnum.MONITOR_TYPE], monitor[MonitorsKeyEnum.CONFIG] ?? {}) === resourceKey);
        return sameResourceMonitor ? { monitor: sameResourceMonitor, reason: MonitorDuplicateReasonEnum.RESOURCE } : null;
    }

    /**
     * @param {string} monitorType
     * @param {Object} config la del formulario o la de la API (con o sin valores por defecto)
     * @returns {string}
     */
    getResourceKey(monitorType, config) {
        const keyParts = [monitorType];
        switch (monitorType) {
            case MonitorTypeEnum.DISK:
                keyParts.push(this.#getComparablePath(config[MonitorsKeyEnum.PATH] || MonitorDefaultEnum.DISK_PATH));
                break;
            case MonitorTypeEnum.NETWORK:
                keyParts.push(String(config[MonitorsKeyEnum.INTERFACE] ?? "").trim().toLowerCase());
                break;
            case MonitorTypeEnum.FOLDER:
                keyParts.push(this.#getComparablePath(config[MonitorsKeyEnum.PATH]), this.#getFilesPattern(config));
                break;
            case MonitorTypeEnum.LOG_PATTERN:
                // el regex no se recorta, igual que en el backend
                keyParts.push(this.#getComparablePath(config[MonitorsKeyEnum.PATH]), this.#getFilesPattern(config), String(config[MonitorsKeyEnum.MATCH] ?? ""));
                break;
        }
        return keyParts.join(RESOURCE_KEY_SEPARATOR);
    }

    #isSameScope(candidateAgentUuid, monitorAgentUuid) {
        return candidateAgentUuid === "" || monitorAgentUuid === "" || candidateAgentUuid === monitorAgentUuid;
    }

    #getFilesPattern(config) {
        return String(config[MonitorsKeyEnum.PATTERN] ?? "").trim() || MonitorDefaultEnum.FILE_PATTERN;
    }

    /**
     * Sin separador final (salvo la raiz) y, en Windows, sin distinguir mayusculas: /var/log/ = /var/log y
     * C:\Logs = c:\logs.
     */
    #getComparablePath(rawPath) {
        let comparablePath = String(rawPath ?? "").trim();
        const isWindowsPath = WINDOWS_PATH_PATTERN.test(comparablePath);
        const rootLength = isWindowsPath ? WINDOWS_ROOT_LENGTH : UNIX_ROOT_LENGTH;
        while (comparablePath.length > rootLength && TRAILING_SEPARATOR_PATTERN.test(comparablePath)) {
            comparablePath = comparablePath.slice(0, -1);
        }
        return isWindowsPath ? comparablePath.toLowerCase() : comparablePath;
    }
}
