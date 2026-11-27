import { AgentsKeyEnum } from "/js/Modules/Agents/Domain/Enums/AgentsKeyEnum.js";
import { AgentsMessageEnum } from "/js/Modules/Agents/Domain/Enums/AgentsMessageEnum.js";
import { RenewAgentTokenResultDto } from "/js/Modules/Agents/Application/RenewAgentToken/RenewAgentTokenResultDto.js";
import { AgentsWriterHttpRepository } from "/js/Modules/Agents/Infrastructure/Repositories/AgentsWriterHttpRepository.js";
import { AgentsException } from "/js/Modules/Agents/Domain/Exceptions/AgentsException.js";

/**
 * Token nuevo para un agente: el anterior deja de valer en el acto. El token no se puede recuperar (la API solo guarda
 * su hash): si se pierde, se renueva y se pone el nuevo en el .env del servidor.
 */
export class RenewAgentTokenService {

    #agentsWriterHttpRepository;

    constructor() {
        this.#agentsWriterHttpRepository = AgentsWriterHttpRepository.getInstance();
    }

    /**
     * @returns {RenewAgentTokenService}
     */
    static getInstance() {
        return new RenewAgentTokenService();
    }

    /**
     * @param {import("./RenewAgentTokenDto.js").RenewAgentTokenDto} renewAgentTokenDto
     * @returns {Promise<RenewAgentTokenResultDto>}
     * @throws {AgentsException}
     */
    async invoke(renewAgentTokenDto) {
        if (!renewAgentTokenDto.getAgentUuid()) {
            AgentsException.badRequestCustom([AgentsMessageEnum.AGENT_UUID_IS_REQUIRED]);
        }

        const apiResponse = await this.#agentsWriterHttpRepository.renewAgentTokenByAgentUuid(
            renewAgentTokenDto.getAgentUuid(), renewAgentTokenDto.getDashboardToken()
        );
        if (!apiResponse.status) {
            AgentsException.fromApiResponse(apiResponse);
        }

        const agent = apiResponse.data ?? {};
        return RenewAgentTokenResultDto.fromPrimitives({
            agentUuid: agent[AgentsKeyEnum.AGENT_UUID],
            agentName: agent[AgentsKeyEnum.AGENT_NAME],
            apiToken: agent[AgentsKeyEnum.API_TOKEN],
            endpointUrl: agent[AgentsKeyEnum.ENDPOINT_URL],
        });
    }
}
