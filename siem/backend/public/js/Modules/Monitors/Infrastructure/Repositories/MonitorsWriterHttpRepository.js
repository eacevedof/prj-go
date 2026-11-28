import { ApiPathEnum } from "/js/Modules/Shared/Domain/Enums/ApiPathEnum.js";
import { HttpRequester } from "/js/Modules/Shared/Infrastructure/Components/HttpRequester.js";

const PATH_MONITORS_SEGMENT = "monitors";

export class MonitorsWriterHttpRepository {

    #httpRequester;

    constructor() {
        this.#httpRequester = HttpRequester.getInstance();
    }

    /**
     * @returns {MonitorsWriterHttpRepository}
     */
    static getInstance() {
        return new MonitorsWriterHttpRepository();
    }

    /**
     * POST /api/v1/projects/:project_uuid/monitors.
     * @param {string} projectUuid
     * @param {Object} monitor claves snake_case del contrato
     * @param {string} dashboardToken
     */
    async createMonitorInProject(projectUuid, monitor, dashboardToken) {
        return this.#httpRequester.postResult(`${ApiPathEnum.PROJECTS}/${encodeURIComponent(projectUuid)}/${PATH_MONITORS_SEGMENT}`, monitor, dashboardToken);
    }

    /**
     * PUT /api/v1/monitors/:monitor_uuid (el monitor entero).
     * @param {string} monitorUuid
     * @param {Object} monitor
     * @param {string} dashboardToken
     */
    async updateMonitorByMonitorUuid(monitorUuid, monitor, dashboardToken) {
        return this.#httpRequester.putResult(`${ApiPathEnum.MONITORS}/${encodeURIComponent(monitorUuid)}`, monitor, dashboardToken);
    }

    /**
     * DELETE /api/v1/monitors/:monitor_uuid.
     * @param {string} monitorUuid
     * @param {string} dashboardToken
     */
    async deleteMonitorByMonitorUuid(monitorUuid, dashboardToken) {
        return this.#httpRequester.deleteResult(`${ApiPathEnum.MONITORS}/${encodeURIComponent(monitorUuid)}`, dashboardToken);
    }
}
