import { ApiPathEnum } from "/js/Modules/Shared/Domain/Enums/ApiPathEnum.js";
import { HttpRequester } from "/js/Modules/Shared/Infrastructure/Components/HttpRequester.js";

export class ProjectsWriterHttpRepository {

    #httpRequester;

    constructor() {
        this.#httpRequester = HttpRequester.getInstance();
    }

    /**
     * @returns {ProjectsWriterHttpRepository}
     */
    static getInstance() {
        return new ProjectsWriterHttpRepository();
    }

    /**
     * POST /api/v1/projects.
     * @param {{project_name: string, project_description: string}} project
     * @param {string} dashboardToken
     */
    async createProject(project, dashboardToken) {
        return this.#httpRequester.postResult(ApiPathEnum.PROJECTS, project, dashboardToken);
    }

    /**
     * PUT /api/v1/projects/:project_uuid (nombre y descripcion).
     * @param {string} projectUuid
     * @param {{project_name: string, project_description: string}} project
     * @param {string} dashboardToken
     */
    async updateProjectByProjectUuid(projectUuid, project, dashboardToken) {
        return this.#httpRequester.putResult(`${ApiPathEnum.PROJECTS}/${encodeURIComponent(projectUuid)}`, project, dashboardToken);
    }

    /**
     * DELETE /api/v1/projects/:project_uuid (borra agentes, monitores y eventos).
     * @param {string} projectUuid
     * @param {string} dashboardToken
     */
    async deleteProjectByProjectUuid(projectUuid, dashboardToken) {
        return this.#httpRequester.deleteResult(`${ApiPathEnum.PROJECTS}/${encodeURIComponent(projectUuid)}`, dashboardToken);
    }
}
