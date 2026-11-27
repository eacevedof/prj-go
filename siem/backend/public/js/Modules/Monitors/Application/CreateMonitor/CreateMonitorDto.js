/**
 * Entrada del caso de uso: los campos del formulario como primitivos (strings con trim, booleanos). Pasarlos al
 * contrato de la API (config de su tipo, intervalo y umbrales) lo hace el servicio con MonitorConfigResolver.
 */
export class CreateMonitorDto {

    #dashboardToken;
    #projectUuid;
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
        this.#projectUuid = String(primitives.projectUuid ?? "").trim();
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
     * @param {Object} primitives
     * @returns {CreateMonitorDto}
     */
    static fromPrimitives(primitives = {}) {
        return new CreateMonitorDto(primitives);
    }

    /**
     * @returns {string}
     */
    getDashboardToken() {
        return this.#dashboardToken;
    }

    /**
     * @returns {string}
     */
    getProjectUuid() {
        return this.#projectUuid;
    }

    /**
     * @returns {string}
     */
    getMonitorType() {
        return this.#monitorType;
    }

    /**
     * @returns {string}
     */
    getMonitorName() {
        return this.#monitorName;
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
     * @returns {string} lo escrito ("" = vacio: el de por defecto de su tipo)
     */
    getIntervalSeconds() {
        return this.#intervalSeconds;
    }

    /**
     * @returns {string} lo escrito ("" = sin umbral)
     */
    getWarningThreshold() {
        return this.#warningThreshold;
    }

    /**
     * @returns {string} lo escrito ("" = sin umbral)
     */
    getCriticalThreshold() {
        return this.#criticalThreshold;
    }

    /**
     * @returns {{path: string, pattern: string, isRecursive: boolean, interface: string, match: string, severity: string,
     *     isLoopbackIncluded: boolean, ignoreProcesses: string, ignorePorts: string, isDockerIncluded: boolean,
     *     isNativeIncluded: boolean}} los campos de config del formulario (los de todos los tipos)
     */
    getConfigFields() {
        return this.#configFields;
    }
}
