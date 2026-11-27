import { HttpCodeEnum } from "/js/Modules/Shared/Domain/Enums/HttpCodeEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { SessionEventEnum } from "/js/Modules/Session/Domain/Enums/SessionEventEnum.js";

import { RenewAgentTokenDto } from "/js/Modules/Agents/Application/RenewAgentToken/RenewAgentTokenDto.js";
import { RenewAgentTokenService } from "/js/Modules/Agents/Application/RenewAgentToken/RenewAgentTokenService.js";
import { AgentsException } from "/js/Modules/Agents/Domain/Exceptions/AgentsException.js";

import { DownloadsEventEnum } from "/js/Modules/Downloads/Domain/Enums/DownloadsEventEnum.js";
import { DownloadsMessageEnum } from "/js/Modules/Downloads/Domain/Enums/DownloadsMessageEnum.js";
import { DownloadsView } from "/js/Modules/Downloads/Infrastructure/Views/DownloadsView.js";

/**
 * Paso 1 del asistente de instalacion (Descargas), pestaña "Ya existe": "Renovar token y usarlo" (ya confirmado) para
 * instalar un agente que existe en un servidor nuevo. Mismo caso de uso que la tabla de agentes (RenewAgentTokenService):
 * el anterior deja de valer y el nuevo, que la API da una sola vez, entra directo en los comandos del paso 2.
 */
export class RenewInstallAgentTokenController {

    #dispatcher;
    #sessionStorer;
    #subscriber;
    #downloadsView;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#sessionStorer = SessionStorer.getInstance();
        this.#subscriber = Subscriber.getInstance();
        this.#downloadsView = DownloadsView.getInstance();
    }

    /**
     * @returns {RenewInstallAgentTokenController}
     */
    static getInstance() {
        return new RenewInstallAgentTokenController();
    }

    init() {
        this.#subscriber.subscribe(DownloadsEventEnum.RENEW_TOKEN_REQUESTED, (request) => this.invoke(request));
    }

    /**
     * @param {{agentUuid: string}} request
     */
    async invoke(request) {
        try {
            const renewAgentTokenResultDto = await RenewAgentTokenService.getInstance().invoke(
                RenewAgentTokenDto.fromPrimitives({
                    dashboardToken: this.#sessionStorer.getDashboardToken(),
                    agentUuid: request.agentUuid,
                })
            );
            this.#downloadsView.renderRenewedAgent({
                agentUuid: request.agentUuid,
                agentName: renewAgentTokenResultDto.getAgentName(),
                apiToken: renewAgentTokenResultDto.getApiToken(),
                endpointUrl: renewAgentTokenResultDto.getEndpointUrl(),
            });
        }
        catch (error) {
            if (error instanceof AgentsException && error.getCode() === HttpCodeEnum.UNAUTHORIZED) {
                this.#dispatcher.dispatch(SessionEventEnum.SESSION_EXPIRED);
                return;
            }
            this.#downloadsView.renderRenewTokenFailed();
            if (error instanceof AgentsException) {
                this.#downloadsView.renderErrors(error.getErrors());
                return;
            }
            console.error("RenewInstallAgentTokenController.invoke", error);
            this.#downloadsView.renderErrors([DownloadsMessageEnum.UNEXPECTED_ERROR]);
        }
    }
}
