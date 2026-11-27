import { HttpCodeEnum } from "/js/Modules/Shared/Domain/Enums/HttpCodeEnum.js";
import { ScreenEnum } from "/js/Modules/Shared/Domain/Enums/ScreenEnum.js";
import { SharedEventEnum } from "/js/Modules/Shared/Domain/Enums/SharedEventEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { SessionEventEnum } from "/js/Modules/Session/Domain/Enums/SessionEventEnum.js";

import { AgentsEventEnum } from "/js/Modules/Agents/Domain/Enums/AgentsEventEnum.js";
import { ListAllAgentsDto } from "/js/Modules/Agents/Application/ListAllAgents/ListAllAgentsDto.js";
import { ListAllAgentsService } from "/js/Modules/Agents/Application/ListAllAgents/ListAllAgentsService.js";
import { AgentsException } from "/js/Modules/Agents/Domain/Exceptions/AgentsException.js";

import { DownloadsMessageEnum } from "/js/Modules/Downloads/Domain/Enums/DownloadsMessageEnum.js";
import { DownloadsView } from "/js/Modules/Downloads/Infrastructure/Views/DownloadsView.js";

/**
 * Paso 1 del asistente de instalacion (Descargas), pestaña "Ya existe": el desplegable con todos los agentes de todos
 * los proyectos (ListAllAgentsService, el mismo caso de uso que la pantalla Agentes). Se pide al entrar en Descargas y
 * tras un alta hecha desde el asistente, para que el nuevo ya salga en la lista.
 */
export class ListInstallAgentsController {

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
     * @returns {ListInstallAgentsController}
     */
    static getInstance() {
        return new ListInstallAgentsController();
    }

    init() {
        this.#subscriber.subscribe(SharedEventEnum.SCREEN_REQUESTED, (request) => {
            if (request.screen !== ScreenEnum.DOWNLOADS) return;
            this.invoke();
        });
        this.#subscriber.subscribe(AgentsEventEnum.AGENT_CREATED_FOR_INSTALL, () => this.invoke());
    }

    async invoke() {
        try {
            const listAllAgentsResultDto = await ListAllAgentsService.getInstance().invoke(
                ListAllAgentsDto.fromPrimitives({ dashboardToken: this.#sessionStorer.getDashboardToken() })
            );
            this.#downloadsView.renderAgents(listAllAgentsResultDto.getAgents());
        }
        catch (error) {
            if (error instanceof AgentsException && error.getCode() === HttpCodeEnum.UNAUTHORIZED) {
                this.#dispatcher.dispatch(SessionEventEnum.SESSION_EXPIRED);
                return;
            }
            if (error instanceof AgentsException) {
                this.#downloadsView.renderErrors(error.getErrors());
                return;
            }
            console.error("ListInstallAgentsController.invoke", error);
            this.#downloadsView.renderErrors([DownloadsMessageEnum.UNEXPECTED_ERROR]);
        }
    }
}
