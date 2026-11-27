import { HttpRequester } from "/js/Modules/Shared/Infrastructure/Components/HttpRequester.js";

const PATH_AGENTS = "/api/v1/agents";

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
        return this.#httpRequester.getResult(PATH_AGENTS, {}, dashboardToken);
    }
}
