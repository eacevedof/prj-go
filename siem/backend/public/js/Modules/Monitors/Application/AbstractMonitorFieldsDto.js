/**
 * Lo comun de la entrada del alta y del cambio de un monitor (la API pide el monitor entero en los dos): el token y
 * los campos del formulario como primitivos (strings con trim, booleanos). Pasarlos al contrato de la API (config de
 * su tipo, intervalo y umbrales) lo hace MonitorPayloadResolver. Cada caso de uso anade su identificador (proyecto o
 * monitor).
 */
export class AbstractMonitorFieldsDto {

    #dashboardToken;
    #monitorType;
    #monitorName;
    #agentUuid;
    #isEnabled;
    #intervalSeconds;
    #warningThreshold;
    #criticalThreshold;
    #configFields;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#dashboardToken = String(primitives.dashboardToken ?? "").trim();
        this.#monitorType = String(primitives.monitorType ?? "").trim();
        this.#monitorName = String(primitives.monitorName ?? "").trim();
        this.#agentUuid = String(primitives.agentUuid ?? "").trim();
        this.#isEnabled = primitives.isEnabled !== false;
        this.#intervalSeconds = String(primitives.intervalSeconds ?? "").trim();
        this.#warningThreshold = String(primitives.warningThreshold ?? "").trim();
        this.#criticalThreshold = String(primitives.criticalThreshold ?? "").trim();
        this.#configFields = Object.freeze({
            path: String(primitives.path ?? "").trim(),
            pattern: String(primitives.pattern ?? "").trim(),
            isRecursive: primitives.isRecursive === true,
            interface: String(primitives.interface ?? "").trim(),
            match: String(primitives.match ?? "").trim(),
            severity: String(primitives.severity ?? "").trim(),
            isLoopbackIncluded: primitives.isLoopbackIncluded === true,
            ignoreProcesses: String(primitives.ignoreProcesses ?? "").trim(),
            ignorePorts: String(primitives.ignorePorts ?? "").trim(),
            // sin marcar en el formulario = false; ausente (otro origen) = true, como en el backend
            isDockerIncluded: primitives.isDockerIncluded !== false,
            isNativeIncluded: primitives.isNativeIncluded !== false,
        });
    }

    /**
     * @returns {string}
     */
    getDashboardToken() {
        return this.#dashboardToken;
    }

    /**
     * @returns {string} "" = todos los agentes del proyecto
     */
    getAgentUuid() {
        return this.#agentUuid;
    }

    /**
     * @returns {boolean}
     */
    isEnabled() {
        return this.#isEnabled;
    }

    /**
     * Lo escrito en el formulario: intervalo y umbrales tal cual ("" = el de por defecto de su tipo / sin umbral) y los
     * campos de config de todos los tipos.
     * @returns {{monitorType: string, monitorName: string, intervalSeconds: string, warningThreshold: string,
     *     criticalThreshold: string, configFields: Object}}
     */
    getWrittenMonitor() {
        return {
            monitorType: this.#monitorType,
            monitorName: this.#monitorName,
            intervalSeconds: this.#intervalSeconds,
            warningThreshold: this.#warningThreshold,
            criticalThreshold: this.#criticalThreshold,
            configFields: this.#configFields,
        };
    }
}
