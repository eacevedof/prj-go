export class ListAllMonitorsResultDto {

    #monitors;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#monitors = Array.isArray(primitives.monitors) ? primitives.monitors : [];
    }

    /**
     * @param {Object} primitives
     * @returns {ListAllMonitorsResultDto}
     */
    static fromPrimitives(primitives = {}) {
        return new ListAllMonitorsResultDto(primitives);
    }

    /**
     * @returns {Object[]} tal cual los da la API (snake_case), ya ordenados por proyecto y nombre
     */
    getMonitors() {
        return this.#monitors;
    }
}
