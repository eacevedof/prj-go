export class GetCveDto {

    #dashboardToken;
    #cveId;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#dashboardToken = String(primitives.dashboardToken ?? "").trim();
        this.#cveId = String(primitives.cveId ?? "").trim();
    }

    /**
     * @param {Object} primitives
     * @returns {GetCveDto}
     */
    static fromPrimitives(primitives = {}) {
        return new GetCveDto(primitives);
    }

    /**
     * @returns {string}
     */
    getDashboardToken() {
        return this.#dashboardToken;
    }

    /**
     * @returns {string} CVE-... o id OSV
     */
    getCveId() {
        return this.#cveId;
    }
}
