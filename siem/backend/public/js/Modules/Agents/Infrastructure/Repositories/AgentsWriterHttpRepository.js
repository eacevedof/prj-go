import { ApiPathEnum } from "/js/Modules/Shared/Domain/Enums/ApiPathEnum.js";
import { HttpRequester } from "/js/Modules/Shared/Infrastructure/Components/HttpRequester.js";

const PATH_AGENTS_SEGMENT = "agents";
const PATH_TOKEN_SEGMENT = "token";

export class AgentsWriterHttpRepository {

    #httpRequester;

    constructor() {
        this.#httpRequester = HttpRequester.getInstance();
    }

    /**
     * @returns {AgentsWriterHttpRepository}
     */
    static getInstance() {
        return new AgentsWriterHttpRepository();
    }

    /**
     * POST /api/v1/projects/:project_uuid/agents: la respuesta trae api_token (solo esta vez).
     * @param {string} projectUuid
     * @param {{agent_name: string, heartbeat_interval_seconds: number}} agent
     * @param {string} dashboardToken
     */
    async createAgentInProject(projectUuid, agent, dashboardToken) {
        return this.#httpRequester.postResult(`${ApiPathEnum.PROJECTS}/${encodeURIComponent(projectUuid)}/${PATH_AGENTS_SEGMENT}`, agent, dashboardToken);
    }

    /**
     * PUT /api/v1/agents/:agent_uuid (nombre, latido y si esta activo; el token no cambia).
     * @param {string} agentUuid
     * @param {{agent_name: string, heartbeat_interval_seconds: number, is_enabled: boolean}} agent
     * @param {string} dashboardToken
     */
    async updateAgentByAgentUuid(agentUuid, agent, dashboardToken) {
        return this.#httpRequester.putResult(`${ApiPathEnum.AGENTS}/${encodeURIComponent(agentUuid)}`, agent, dashboardToken);
    }

    /**
     * POST /api/v1/agents/:agent_uuid/token: token nuevo (la respuesta lo trae en claro, solo esta vez).
     * @param {string} agentUuid
     * @param {string} dashboardToken
     */
    async renewAgentTokenByAgentUuid(agentUuid, dashboardToken) {
        return this.#httpRequester.postResult(`${ApiPathEnum.AGENTS}/${encodeURIComponent(agentUuid)}/${PATH_TOKEN_SEGMENT}`, {}, dashboardToken);
    }

    /**
     * DELETE /api/v1/agents/:agent_uuid.
     * @param {string} agentUuid
     * @param {string} dashboardToken
     */
    async deleteAgentByAgentUuid(agentUuid, dashboardToken) {
        return this.#httpRequester.deleteResult(`${ApiPathEnum.AGENTS}/${encodeURIComponent(agentUuid)}`, dashboardToken);
    }
}
