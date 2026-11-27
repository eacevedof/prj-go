/**
 * Resultado del caso de uso: el agente y su api_token NUEVO, que la API solo devuelve esta vez.
 */
export class RenewAgentTokenResultDto {

    #agentUuid;
    #agentName;
    #apiToken;
    #endpointUrl;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#agentUuid = String(primitives.agentUuid ?? "").trim();
        this.#agentName = String(primitives.agentName ?? "").trim();
        this.#apiToken = String(primitives.apiToken ?? "").trim();
        this.#endpointUrl = String(primitives.endpointUrl ?? "").trim();
    }

    /**
     * @param {Object} primitives
     * @returns {RenewAgentTokenResultDto}
     */
    static fromPrimitives(primitives = {}) {
        return new RenewAgentTokenResultDto(primitives);
    }

    /**
     * @returns {string}
     */
    getAgentUuid() {
        return this.#agentUuid;
    }

    /**
     * @returns {string}
     */
    getAgentName() {
        return this.#agentName;
    }

    /**
     * @returns {string}
     */
    getApiToken() {
        return this.#apiToken;
    }

    /**
     * @returns {string} la url de ingesta segun el backend (APP_BASE_URL): la que va en el .env del agente
     */
    getEndpointUrl() {
        return this.#endpointUrl;
    }
}
