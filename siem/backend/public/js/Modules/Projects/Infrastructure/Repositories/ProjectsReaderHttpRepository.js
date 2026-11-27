import { HttpRequester } from "/js/Modules/Shared/Infrastructure/Components/HttpRequester.js";

const PATH_PROJECTS = "/api/v1/projects";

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
        return this.#httpRequester.getResult(`${PATH_PROJECTS}/${encodeURIComponent(projectUuid)}`, {}, dashboardToken);
    }
}
