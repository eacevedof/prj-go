import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { AgentsEventEnum } from "/js/Modules/Agents/Domain/Enums/AgentsEventEnum.js";
import { AgentFormView } from "/js/Modules/Agents/Infrastructure/Views/AgentFormView.js";

import { DownloadsEventEnum } from "/js/Modules/Downloads/Domain/Enums/DownloadsEventEnum.js";
import { DownloadsView } from "/js/Modules/Downloads/Infrastructure/Views/DownloadsView.js";

/**
 * Paso 1 del asistente de instalacion (Descargas): "Crear agente" abre el modal de alta de agente de todo el panel
 * (AgentFormView; el alta la hace CreateAgentController) y, hecha, su api_token (la API lo da una sola vez) entra
 * directamente en los comandos del paso 2.
 */
export class CreateInstallAgentController {

    #subscriber;
    #agentFormView;
    #downloadsView;

    constructor() {
        this.#subscriber = Subscriber.getInstance();
        this.#agentFormView = AgentFormView.getInstance();
        this.#downloadsView = DownloadsView.getInstance();
    }

    /**
     * @returns {CreateInstallAgentController}
     */
    static getInstance() {
        return new CreateInstallAgentController();
    }

    init() {
        this.#subscriber.subscribe(DownloadsEventEnum.CREATE_AGENT_REQUESTED, () => this.#agentFormView.openCreateForInstall());
        this.#subscriber.subscribe(AgentsEventEnum.AGENT_CREATED_FOR_INSTALL, (agent) => this.#downloadsView.renderCreatedAgent(agent));
    }
}
