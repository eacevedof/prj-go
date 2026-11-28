import { HttpCodeEnum } from "/js/Modules/Shared/Domain/Enums/HttpCodeEnum.js";
import { ScreenEnum } from "/js/Modules/Shared/Domain/Enums/ScreenEnum.js";
import { SharedEventEnum } from "/js/Modules/Shared/Domain/Enums/SharedEventEnum.js";
import { SharedMessageEnum } from "/js/Modules/Shared/Domain/Enums/SharedMessageEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { SessionEventEnum } from "/js/Modules/Session/Domain/Enums/SessionEventEnum.js";

import { AgentsEventEnum } from "/js/Modules/Agents/Domain/Enums/AgentsEventEnum.js";
import { ListAllAgentsDto } from "/js/Modules/Agents/Application/ListAllAgents/ListAllAgentsDto.js";
import { ListAllAgentsService } from "/js/Modules/Agents/Application/ListAllAgents/ListAllAgentsService.js";
import { AgentsListView } from "/js/Modules/Agents/Infrastructure/Views/AgentsListView.js";
import { AgentsException } from "/js/Modules/Agents/Domain/Exceptions/AgentsException.js";

/**
 * Pantalla Agentes (#/agents): pide todos los agentes de todos los proyectos al entrar y en cada auto-refresco
 * (SCREEN_REQUESTED) y avisa con ALL_AGENTS_LISTED; la tabla la filtra y la pinta FilterAllAgentsController (en el
 * mismo dispatch, que es sincrono). Cierra el pintado con SCREEN_RENDERED (auto-refresco, pie y ?do=), tambien tras
 * un error: si el backend vuelve, la pantalla se recupera sin recargar.
 */
export class ListAllAgentsController {

    #dispatcher;
    #sessionStorer;
    #subscriber;
    #agentsListView;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#sessionStorer = SessionStorer.getInstance();
        this.#subscriber = Subscriber.getInstance();
        this.#agentsListView = AgentsListView.getInstance();
    }

    /**
     * @returns {ListAllAgentsController}
     */
    static getInstance() {
        return new ListAllAgentsController();
    }

    init() {
        this.#subscriber.subscribe(SharedEventEnum.SCREEN_REQUESTED, (request) => {
            if (request.screen !== ScreenEnum.AGENTS) return;
            this.invoke();
        });
    }

    async invoke() {
        try {
            const listAllAgentsResultDto = await ListAllAgentsService.getInstance().invoke(
                ListAllAgentsDto.fromPrimitives({ dashboardToken: this.#sessionStorer.getDashboardToken() })
            );
            this.#agentsListView.renderErrors([]);
            this.#dispatcher.dispatch(AgentsEventEnum.ALL_AGENTS_LISTED, {
                agents: listAllAgentsResultDto.getAgents(),
                serverNow: listAllAgentsResultDto.getServerNow(),
            });
        }
        catch (error) {
            if (error instanceof AgentsException && error.getCode() === HttpCodeEnum.UNAUTHORIZED) {
                this.#dispatcher.dispatch(SessionEventEnum.SESSION_EXPIRED);
                return;
            }
            if (error instanceof AgentsException) {
                this.#agentsListView.renderErrors(error.getErrors());
            }
            else {
                console.error("ListAllAgentsController.invoke", error);
                this.#agentsListView.renderErrors([SharedMessageEnum.UNEXPECTED_ERROR]);
            }
        }
        this.#dispatcher.dispatch(SharedEventEnum.SCREEN_RENDERED, { isAutoRefreshed: true });
    }
}
