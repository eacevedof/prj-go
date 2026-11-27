export class ListAllAgentsResultDto {

    #agents;
    #serverNow;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#agents = Array.isArray(primitives.agents) ? primitives.agents : [];
        this.#serverNow = String(primitives.serverNow ?? "").trim();
    }

    /**
     * @param {Object} primitives
     * @returns {ListAllAgentsResultDto}
     */
    static fromPrimitives(primitives = {}) {
        return new ListAllAgentsResultDto(primitives);
    }

    /**
     * @returns {Object[]} tal cual los da la API (snake_case), ya ordenados por proyecto y nombre
     */
    getAgents() {
        return this.#agents;
    }

    /**
     * @returns {string} UTC del servidor (para el "hace X")
     */
    getServerNow() {
        return this.#serverNow;
    }
}
