export class ListAllAgentsDto {

    #dashboardToken;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#dashboardToken = String(primitives.dashboardToken ?? "").trim();
    }

    /**
     * @param {Object} primitives
     * @returns {ListAllAgentsDto}
     */
    static fromPrimitives(primitives = {}) {
        return new ListAllAgentsDto(primitives);
    }

    /**
     * @returns {string}
     */
    getDashboardToken() {
        return this.#dashboardToken;
    }
}
