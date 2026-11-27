import { AgentsKeyEnum } from "/js/Modules/Agents/Domain/Enums/AgentsKeyEnum.js";
import { ListAllAgentsResultDto } from "/js/Modules/Agents/Application/ListAllAgents/ListAllAgentsResultDto.js";
import { AgentsReaderHttpRepository } from "/js/Modules/Agents/Infrastructure/Repositories/AgentsReaderHttpRepository.js";
import { AgentsException } from "/js/Modules/Agents/Domain/Exceptions/AgentsException.js";

/**
 * Todos los agentes de todos los proyectos, para la pantalla Agentes (#/agents).
 */
export class ListAllAgentsService {

    #agentsReaderHttpRepository;

    constructor() {
        this.#agentsReaderHttpRepository = AgentsReaderHttpRepository.getInstance();
    }

    /**
     * @returns {ListAllAgentsService}
     */
    static getInstance() {
        return new ListAllAgentsService();
    }

    /**
     * @param {import("./ListAllAgentsDto.js").ListAllAgentsDto} listAllAgentsDto
     * @returns {Promise<ListAllAgentsResultDto>}
     * @throws {AgentsException}
     */
    async invoke(listAllAgentsDto) {
        const apiResponse = await this.#agentsReaderHttpRepository.getAllAgents(listAllAgentsDto.getDashboardToken());
        if (!apiResponse.status) {
            AgentsException.fromApiResponse(apiResponse);
        }
        return ListAllAgentsResultDto.fromPrimitives({
            agents: apiResponse.data?.[AgentsKeyEnum.AGENTS],
            serverNow: apiResponse.data?.[AgentsKeyEnum.SERVER_NOW],
        });
    }
}
