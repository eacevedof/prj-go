/**
 * Entrada del caso de uso: los monitores del proyecto (objetos planos de la API) y los filtros de la tabla.
 */
export class FilterMonitorsDto {

    #monitors;
    #monitorText;
    #monitorScope;
    #monitorType;
    #monitorEnabled;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#monitors = Array.isArray(primitives.monitors) ? primitives.monitors : [];
        this.#monitorText = String(primitives.monitorText ?? "").trim();
        this.#monitorScope = String(primitives.monitorScope ?? "").trim();
        this.#monitorType = String(primitives.monitorType ?? "").trim();
        this.#monitorEnabled = String(primitives.monitorEnabled ?? "").trim();
    }

    /**
     * @param {Object} primitives
     * @returns {FilterMonitorsDto}
     */
    static fromPrimitives(primitives = {}) {
        return new FilterMonitorsDto(primitives);
    }

    /**
     * @returns {Object[]}
     */
    getMonitors() {
        return this.#monitors;
    }

    /**
     * @returns {string}
     */
    getMonitorText() {
        return this.#monitorText;
    }

    /**
     * @returns {string}
     */
    getMonitorScope() {
        return this.#monitorScope;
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
    getMonitorEnabled() {
        return this.#monitorEnabled;
    }
}
