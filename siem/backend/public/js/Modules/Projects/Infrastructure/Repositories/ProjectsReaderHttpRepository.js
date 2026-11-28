import { ApiPathEnum } from "/js/Modules/Shared/Domain/Enums/ApiPathEnum.js";
import { HttpRequester } from "/js/Modules/Shared/Infrastructure/Components/HttpRequester.js";

export class ProjectsReaderHttpRepository {

    #httpRequester;

    constructor() {
        this.#httpRequester = HttpRequester.getInstance();
    }

    /**
     * @returns {ProjectsReaderHttpRepository}
     */
    static getInstance() {
        return new ProjectsReaderHttpRepository();
    }

    /**
     * GET /api/v1/projects/:project_uuid: {project, agents[]} (cada agente con su host y client_path).
     * @param {string} projectUuid
     * @param {string} dashboardToken
     */
    async getProjectDetailByProjectUuid(projectUuid, dashboardToken) {
        return this.#httpRequester.getResult(`${ApiPathEnum.PROJECTS}/${encodeURIComponent(projectUuid)}`, {}, dashboardToken);
    }
}
