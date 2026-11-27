import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { AgentsEventEnum } from "/js/Modules/Agents/Domain/Enums/AgentsEventEnum.js";
import { AgentsMessageEnum } from "/js/Modules/Agents/Domain/Enums/AgentsMessageEnum.js";
import { FilterAgentsDto } from "/js/Modules/Agents/Application/FilterAgents/FilterAgentsDto.js";
import { FilterAgentsService } from "/js/Modules/Agents/Application/FilterAgents/FilterAgentsService.js";
import { AgentsListView } from "/js/Modules/Agents/Infrastructure/Views/AgentsListView.js";

/**
 * Tabla de la pantalla Agentes (#/agents): la pinta cada vez que llega la lista (ALL_AGENTS_LISTED, tambien en el
 * auto-refresco) y cada vez que cambia un filtro, con el caso de uso de siempre (FilterAgents). Guarda los ultimos
 * agentes recibidos para filtrar sin volver a pedirlos.
 */
export class FilterAllAgentsController {

    #subscriber;
    #agentsListView;
    #agents = [];
    #serverNow = "";

    constructor() {
        this.#subscriber = Subscriber.getInstance();
        this.#agentsListView = AgentsListView.getInstance();
    }

    /**
     * @returns {FilterAllAgentsController}
     */
    static getInstance() {
        return new FilterAllAgentsController();
    }

    init() {
        this.#subscriber.subscribe(AgentsEventEnum.ALL_AGENTS_LISTED, (request) => {
            this.#agents = Array.isArray(request.agents) ? request.agents : [];
            this.#serverNow = String(request.serverNow ?? "");
            this.invoke({ filters: this.#agentsListView.getFilters() });
        });
        this.#subscriber.subscribe(AgentsEventEnum.ALL_AGENTS_FILTERS_CHANGED, (request) => this.invoke(request));
    }

    /**
     * @param {{filters: {agentText: string, agentStatus: string}}} request
     */
    invoke(request) {
        try {
            const filterAgentsResultDto = FilterAgentsService.getInstance().invoke(
                FilterAgentsDto.fromPrimitives({
                    agents: this.#agents,
                    agentText: request.filters?.agentText,
                    agentStatus: request.filters?.agentStatus,
                })
            );
            this.#agentsListView.renderAgents(
                filterAgentsResultDto.getFilteredAgents(),
                filterAgentsResultDto.getAgentsTotal(),
                filterAgentsResultDto.hasFilters(),
                this.#serverNow,
            );
        }
        catch (error) {
            console.error("FilterAllAgentsController.invoke", error);
            this.#agentsListView.renderErrors([AgentsMessageEnum.UNEXPECTED_ERROR]);
        }
    }
}
