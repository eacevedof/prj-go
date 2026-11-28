import { ApiPathEnum } from "/js/Modules/Shared/Domain/Enums/ApiPathEnum.js";
import { HttpRequester } from "/js/Modules/Shared/Infrastructure/Components/HttpRequester.js";

const PATH_MONITORS_SEGMENT = "monitors";

export class MonitorsReaderHttpRepository {

    #httpRequester;

    constructor() {
        this.#httpRequester = HttpRequester.getInstance();
    }

    /**
     * @returns {MonitorsReaderHttpRepository}
     */
    static getInstance() {
        return new MonitorsReaderHttpRepository();
    }

    /**
     * GET /api/v1/projects/:project_uuid/monitors: {monitors[]} (cada uno con states[]).
     * @param {string} projectUuid
     * @param {string} dashboardToken
     */
    async getMonitorsByProjectUuid(projectUuid, dashboardToken) {
        return this.#httpRequester.getResult(`${ApiPathEnum.PROJECTS}/${encodeURIComponent(projectUuid)}/${PATH_MONITORS_SEGMENT}`, {}, dashboardToken);
    }

    /**
     * GET /api/v1/monitors: {monitors[]} de todos los proyectos (cada uno con project_name).
     * @param {string} dashboardToken
     */
    async getAllMonitors(dashboardToken) {
        return this.#httpRequester.getResult(ApiPathEnum.MONITORS, {}, dashboardToken);
    }
}
