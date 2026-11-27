import { HttpCodeEnum } from "/js/Modules/Shared/Domain/Enums/HttpCodeEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";
import { NavigationView } from "/js/Modules/Shared/Infrastructure/Views/NavigationView.js";

import { SessionEventEnum } from "/js/Modules/Session/Domain/Enums/SessionEventEnum.js";

import { AgentsEventEnum } from "/js/Modules/Agents/Domain/Enums/AgentsEventEnum.js";
import { AgentsMessageEnum } from "/js/Modules/Agents/Domain/Enums/AgentsMessageEnum.js";
import { AgentsTextEnum } from "/js/Modules/Agents/Domain/Enums/AgentsTextEnum.js";
import { RenewAgentTokenDto } from "/js/Modules/Agents/Application/RenewAgentToken/RenewAgentTokenDto.js";
import { RenewAgentTokenService } from "/js/Modules/Agents/Application/RenewAgentToken/RenewAgentTokenService.js";
import { AgentFormView } from "/js/Modules/Agents/Infrastructure/Views/AgentFormView.js";
import { AgentsTableView } from "/js/Modules/Agents/Infrastructure/Views/AgentsTableView.js";
import { AgentsException } from "/js/Modules/Agents/Domain/Exceptions/AgentsException.js";

/**
 * "Renovar token" en la fila de un agente (ya confirmado): token nuevo, el anterior deja de valer. El nuevo se enseña
 * UNA vez en el bloque del token del detalle (con el .env montado), igual que tras el alta.
 */
export class RenewAgentTokenController {

    #dispatcher;
    #sessionStorer;
    #subscriber;
    #textFormatter;
    #navigationView;
    #agentFormView;
    #agentsTableView;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#sessionStorer = SessionStorer.getInstance();
        this.#subscriber = Subscriber.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#navigationView = NavigationView.getInstance();
        this.#agentFormView = AgentFormView.getInstance();
        this.#agentsTableView = AgentsTableView.getInstance();
    }

    /**
     * @returns {RenewAgentTokenController}
     */
    static getInstance() {
        return new RenewAgentTokenController();
    }

    init() {
        this.#subscriber.subscribe(AgentsEventEnum.RENEW_TOKEN_REQUESTED, (request) => this.invoke(request));
    }

    /**
     * @param {{projectUuid: string, agentUuid: string, agentName: string}} request
     */
    async invoke(request) {
        try {
            const renewAgentTokenResultDto = await RenewAgentTokenService.getInstance().invoke(
                RenewAgentTokenDto.fromPrimitives({
                    dashboardToken: this.#sessionStorer.getDashboardToken(),
                    agentUuid: request.agentUuid,
                })
            );
            this.#agentFormView.renderRenewedToken({
                projectUuid: request.projectUuid,
                agentName: renewAgentTokenResultDto.getAgentName(),
                apiToken: renewAgentTokenResultDto.getApiToken(),
                endpointUrl: renewAgentTokenResultDto.getEndpointUrl(),
            });
            this.#agentsTableView.renderMessage(
                this.#textFormatter.getFormatted(AgentsTextEnum.TOKEN_RENEWED, renewAgentTokenResultDto.getAgentName())
            );
        }
        catch (error) {
            if (error instanceof AgentsException && error.getCode() === HttpCodeEnum.UNAUTHORIZED) {
                this.#dispatcher.dispatch(SessionEventEnum.SESSION_EXPIRED);
                return;
            }
            if (error instanceof AgentsException) {
                this.#agentsTableView.renderErrors(error.getErrors());
            }
            else {
                console.error("RenewAgentTokenController.invoke", error);
                this.#agentsTableView.renderErrors([AgentsMessageEnum.UNEXPECTED_ERROR]);
            }
        }
        this.#navigationView.renderCurrentScreen();
    }
}
