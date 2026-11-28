import { ApiPathEnum } from "/js/Modules/Shared/Domain/Enums/ApiPathEnum.js";
import { HttpRequester } from "/js/Modules/Shared/Infrastructure/Components/HttpRequester.js";

export class DashboardReaderHttpRepository {

    #httpRequester;

    constructor() {
        this.#httpRequester = HttpRequester.getInstance();
    }

    /**
     * @returns {DashboardReaderHttpRepository}
     */
    static getInstance() {
        return new DashboardReaderHttpRepository();
    }

    /**
     * GET /api/v1/dashboard: {server, projects[]}.
     * @param {string} dashboardToken
     */
    async getDashboard(dashboardToken) {
        return this.#httpRequester.getResult(ApiPathEnum.DASHBOARD, {}, dashboardToken);
    }

    /**
     * GET /api/v1/projects/:project_uuid: {project, agents[]} (cada agente con sus sources[]).
     * @param {string} projectUuid
     * @param {string} dashboardToken
     */
    async getProjectDetailByProjectUuid(projectUuid, dashboardToken) {
        return this.#httpRequester.getResult(`${ApiPathEnum.PROJECTS}/${encodeURIComponent(projectUuid)}`, {}, dashboardToken);
    }
}
