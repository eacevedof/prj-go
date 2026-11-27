import { SearchTextNormalizer } from "/js/Modules/Shared/Domain/Services/SearchTextNormalizer.js";

import { AgentsKeyEnum } from "/js/Modules/Agents/Domain/Enums/AgentsKeyEnum.js";

/**
 * Filtros de la tabla de agentes de un proyecto y de la pantalla Agentes (todos). Se aplican en el front: la API ya
 * trae todos. El texto se compara sin tildes ni mayusculas ("produccion" encuentra "Producción").
 */
export class AgentsFilterer {

    #searchTextNormalizer;

    constructor() {
        this.#searchTextNormalizer = SearchTextNormalizer.getInstance();
    }

    /**
     * @returns {AgentsFilterer}
     */
    static getInstance() {
        return new AgentsFilterer();
    }

    /**
     * @param {Object[]} agents tal cual los da la API
     * @param {{agentText: string, agentStatus: string}} filters vacio = sin ese filtro
     * @returns {Object[]}
     */
    getFiltered(agents, filters) {
        const agentText = this.#searchTextNormalizer.getNormalized(filters.agentText ?? "");
        const agentStatus = String(filters.agentStatus ?? "");
        return agents.filter((agent) => {
            if (agentStatus && agent[AgentsKeyEnum.AGENT_STATUS] !== agentStatus) return false;
            if (!agentText) return true;
            return this.#getSearchableText(agent).includes(agentText);
        });
    }

    /**
     * @param {{agentText: string, agentStatus: string}} filters
     * @returns {boolean}
     */
    hasFilters(filters) {
        return Boolean(String(filters.agentText ?? "").trim() || filters.agentStatus);
    }

    /**
     * El texto busca en id, uuid, nombre, lo que el agente dice de su host (nombre, sistema, ip, version, ruta) y, en
     * la pantalla Agentes, el nombre de su proyecto.
     */
    #getSearchableText(agent) {
        return this.#searchTextNormalizer.getNormalized([
            agent[AgentsKeyEnum.AGENT_ID],
            agent[AgentsKeyEnum.AGENT_UUID],
            agent[AgentsKeyEnum.AGENT_NAME],
            agent[AgentsKeyEnum.HOST_NAME],
            agent[AgentsKeyEnum.HOST_OS],
            agent[AgentsKeyEnum.HOST_IP],
            agent[AgentsKeyEnum.CLIENT_VERSION],
            agent[AgentsKeyEnum.CLIENT_PATH],
            agent[AgentsKeyEnum.PROJECT_NAME],
        ].map((value) => String(value ?? "")).join(" "));
    }
}
