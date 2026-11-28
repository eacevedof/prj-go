import { ApiPathEnum } from "/js/Modules/Shared/Domain/Enums/ApiPathEnum.js";
import { HttpRequester } from "/js/Modules/Shared/Infrastructure/Components/HttpRequester.js";

export class AgentsReaderHttpRepository {

    #httpRequester;

    constructor() {
        this.#httpRequester = HttpRequester.getInstance();
    }

    /**
     * @returns {AgentsReaderHttpRepository}
     */
    static getInstance() {
        return new AgentsReaderHttpRepository();
    }

    /**
     * GET /api/v1/agents: {server_now, agents[]} de todos los proyectos (cada uno con project_uuid y project_name).
     * @param {string} dashboardToken
     */
    async getAllAgents(dashboardToken) {
        return this.#httpRequester.getResult(ApiPathEnum.AGENTS, {}, dashboardToken);
    }
}
