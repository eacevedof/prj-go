import { ApiPathEnum } from "/js/Modules/Shared/Domain/Enums/ApiPathEnum.js";
import { HttpRequester } from "/js/Modules/Shared/Infrastructure/Components/HttpRequester.js";

export class CvesReaderHttpRepository {

    #httpRequester;

    constructor() {
        this.#httpRequester = HttpRequester.getInstance();
    }

    /**
     * @returns {CvesReaderHttpRepository}
     */
    static getInstance() {
        return new CvesReaderHttpRepository();
    }

    /**
     * GET /api/v1/cves: {checked_at, next_check_at, check_interval_seconds, components[]} (cada uno con sus cves[]).
     * @param {string} dashboardToken
     */
    async getCves(dashboardToken) {
        return this.#httpRequester.getResult(ApiPathEnum.CVES, {}, dashboardToken);
    }

    /**
     * GET /api/v1/cves/:cve_id: la ficha de una CVE (CVE-... o id OSV) con las piezas del inventario que afecta.
     * @param {string} cveId
     * @param {string} dashboardToken
     */
    async getCveByCveId(cveId, dashboardToken) {
        return this.#httpRequester.getResult(`${ApiPathEnum.CVES}/${encodeURIComponent(cveId)}`, {}, dashboardToken);
    }
}
