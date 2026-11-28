import { HttpCodeEnum } from "/js/Modules/Shared/Domain/Enums/HttpCodeEnum.js";
import { ScreenEnum } from "/js/Modules/Shared/Domain/Enums/ScreenEnum.js";
import { SharedEventEnum } from "/js/Modules/Shared/Domain/Enums/SharedEventEnum.js";
import { SharedMessageEnum } from "/js/Modules/Shared/Domain/Enums/SharedMessageEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { SessionEventEnum } from "/js/Modules/Session/Domain/Enums/SessionEventEnum.js";

import { MonitorsEventEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsEventEnum.js";
import { MonitorsMessageEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsMessageEnum.js";
import { ListAllMonitorsDto } from "/js/Modules/Monitors/Application/ListAllMonitors/ListAllMonitorsDto.js";
import { ListAllMonitorsService } from "/js/Modules/Monitors/Application/ListAllMonitors/ListAllMonitorsService.js";
import { MonitorsListView } from "/js/Modules/Monitors/Infrastructure/Views/MonitorsListView.js";
import { MonitorsException } from "/js/Modules/Monitors/Domain/Exceptions/MonitorsException.js";

/**
 * Pantalla Monitores (#/monitors): pide todos los monitores de todos los proyectos al entrar y en cada auto-refresco
 * (SCREEN_REQUESTED) y avisa con ALL_MONITORS_LISTED; la tabla la filtra y la pinta FilterAllMonitorsController.
 * Cierra con SCREEN_RENDERED (auto-refresco), tambien tras un error, como la portada.
 */
export class ListAllMonitorsController {

    #dispatcher;
    #sessionStorer;
    #subscriber;
    #monitorsListView;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#sessionStorer = SessionStorer.getInstance();
        this.#subscriber = Subscriber.getInstance();
        this.#monitorsListView = MonitorsListView.getInstance();
    }

    /**
     * @returns {ListAllMonitorsController}
     */
    static getInstance() {
        return new ListAllMonitorsController();
    }

    init() {
        this.#subscriber.subscribe(SharedEventEnum.SCREEN_REQUESTED, (request) => {
            if (request.screen !== ScreenEnum.MONITORS) return;
            this.invoke();
        });
    }

    async invoke() {
        try {
            const listAllMonitorsResultDto = await ListAllMonitorsService.getInstance().invoke(
                ListAllMonitorsDto.fromPrimitives({ dashboardToken: this.#sessionStorer.getDashboardToken() })
            );
            this.#monitorsListView.renderErrors([]);
            this.#dispatcher.dispatch(MonitorsEventEnum.ALL_MONITORS_LISTED, { monitors: listAllMonitorsResultDto.getMonitors() });
        }
        catch (error) {
            if (error instanceof MonitorsException && error.getCode() === HttpCodeEnum.UNAUTHORIZED) {
                this.#dispatcher.dispatch(SessionEventEnum.SESSION_EXPIRED);
                return;
            }
            if (error instanceof MonitorsException) {
                this.#monitorsListView.renderErrors(error.getErrors());
            }
            else {
                console.error("ListAllMonitorsController.invoke", error);
                this.#monitorsListView.renderErrors([SharedMessageEnum.UNEXPECTED_ERROR]);
            }
        }
        this.#dispatcher.dispatch(SharedEventEnum.SCREEN_RENDERED, { isAutoRefreshed: true });
    }
}
