import { HttpCodeEnum } from "/js/Modules/Shared/Domain/Enums/HttpCodeEnum.js";
import { ScreenEnum } from "/js/Modules/Shared/Domain/Enums/ScreenEnum.js";
import { SharedEventEnum } from "/js/Modules/Shared/Domain/Enums/SharedEventEnum.js";
import { SharedMessageEnum } from "/js/Modules/Shared/Domain/Enums/SharedMessageEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { SessionEventEnum } from "/js/Modules/Session/Domain/Enums/SessionEventEnum.js";

import { CvesEventEnum } from "/js/Modules/Cves/Domain/Enums/CvesEventEnum.js";
import { CvesMessageEnum } from "/js/Modules/Cves/Domain/Enums/CvesMessageEnum.js";
import { ListCvesDto } from "/js/Modules/Cves/Application/ListCves/ListCvesDto.js";
import { ListCvesService } from "/js/Modules/Cves/Application/ListCves/ListCvesService.js";
import { CvesView } from "/js/Modules/Cves/Infrastructure/Views/CvesView.js";
import { CvesException } from "/js/Modules/Cves/Domain/Exceptions/CvesException.js";

/**
 * Pantalla Vulnerabilidades (#/cves): pide el inventario con sus CVE al entrar y en cada auto-refresco
 * (SCREEN_REQUESTED), pinta la cabecera de la comprobacion y avisa con CVES_LISTED; la tabla la filtra y la pinta
 * FilterCvesController. Cierra con SCREEN_RENDERED (auto-refresco), tambien tras un error, como la portada.
 */
export class ListCvesController {

    #dispatcher;
    #sessionStorer;
    #subscriber;
    #cvesView;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#sessionStorer = SessionStorer.getInstance();
        this.#subscriber = Subscriber.getInstance();
        this.#cvesView = CvesView.getInstance();
    }

    /**
     * @returns {ListCvesController}
     */
    static getInstance() {
        return new ListCvesController();
    }

    init() {
        this.#subscriber.subscribe(SharedEventEnum.SCREEN_REQUESTED, (request) => {
            if (request.screen !== ScreenEnum.CVES) return;
            this.invoke();
        });
    }

    async invoke() {
        try {
            const listCvesResultDto = await ListCvesService.getInstance().invoke(
                ListCvesDto.fromPrimitives({ dashboardToken: this.#sessionStorer.getDashboardToken() })
            );
            this.#cvesView.renderErrors([]);
            this.#cvesView.renderCheck(
                listCvesResultDto.getCheckedAt(), listCvesResultDto.getNextCheckAt(), listCvesResultDto.getCheckIntervalSeconds()
            );
            this.#dispatcher.dispatch(CvesEventEnum.CVES_LISTED, { components: listCvesResultDto.getComponents() });
        }
        catch (error) {
            if (error instanceof CvesException && error.getCode() === HttpCodeEnum.UNAUTHORIZED) {
                this.#dispatcher.dispatch(SessionEventEnum.SESSION_EXPIRED);
                return;
            }
            if (error instanceof CvesException) {
                this.#cvesView.renderErrors(error.getErrors());
            }
            else {
                console.error("ListCvesController.invoke", error);
                this.#cvesView.renderErrors([SharedMessageEnum.UNEXPECTED_ERROR]);
            }
        }
        this.#dispatcher.dispatch(SharedEventEnum.SCREEN_RENDERED, { isAutoRefreshed: true });
    }
}
