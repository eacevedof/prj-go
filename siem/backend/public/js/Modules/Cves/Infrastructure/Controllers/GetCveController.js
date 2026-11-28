import { BreadcrumbsTextEnum } from "/js/Modules/Shared/Domain/Enums/BreadcrumbsTextEnum.js";
import { HttpCodeEnum } from "/js/Modules/Shared/Domain/Enums/HttpCodeEnum.js";
import { RouteHashEnum } from "/js/Modules/Shared/Domain/Enums/RouteHashEnum.js";
import { ScreenEnum } from "/js/Modules/Shared/Domain/Enums/ScreenEnum.js";
import { SharedEventEnum } from "/js/Modules/Shared/Domain/Enums/SharedEventEnum.js";
import { SharedMessageEnum } from "/js/Modules/Shared/Domain/Enums/SharedMessageEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";
import { NavigationView } from "/js/Modules/Shared/Infrastructure/Views/NavigationView.js";

import { SessionEventEnum } from "/js/Modules/Session/Domain/Enums/SessionEventEnum.js";

import { CvesMessageEnum } from "/js/Modules/Cves/Domain/Enums/CvesMessageEnum.js";
import { GetCveDto } from "/js/Modules/Cves/Application/GetCve/GetCveDto.js";
import { GetCveService } from "/js/Modules/Cves/Application/GetCve/GetCveService.js";
import { CveDetailView } from "/js/Modules/Cves/Infrastructure/Views/CveDetailView.js";
import { CvesException } from "/js/Modules/Cves/Domain/Exceptions/CvesException.js";

/**
 * Ficha de una CVE (#/cves/<cve_id>): la pide al entrar y en cada auto-refresco y completa las migas con su id.
 * Cierra con SCREEN_RENDERED (auto-refresco), tambien tras un error, como la portada.
 */
export class GetCveController {

    #dispatcher;
    #sessionStorer;
    #subscriber;
    #navigationView;
    #cveDetailView;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#sessionStorer = SessionStorer.getInstance();
        this.#subscriber = Subscriber.getInstance();
        this.#navigationView = NavigationView.getInstance();
        this.#cveDetailView = CveDetailView.getInstance();
    }

    /**
     * @returns {GetCveController}
     */
    static getInstance() {
        return new GetCveController();
    }

    init() {
        this.#subscriber.subscribe(SharedEventEnum.SCREEN_REQUESTED, (request) => {
            if (request.screen !== ScreenEnum.CVE_DETAIL) return;
            this.invoke({ cveId: request.pathParam ?? "" });
        });
    }

    /**
     * @param {{cveId: string}} request
     */
    async invoke(request) {
        this.#navigationView.renderBreadcrumbs([
            { label: BreadcrumbsTextEnum.CVES, hash: RouteHashEnum.CVES },
            { label: request.cveId },
        ]);
        try {
            const getCveResultDto = await GetCveService.getInstance().invoke(
                GetCveDto.fromPrimitives({ dashboardToken: this.#sessionStorer.getDashboardToken(), cveId: request.cveId })
            );
            this.#cveDetailView.renderErrors([]);
            this.#cveDetailView.renderCve(getCveResultDto.getCve());
        }
        catch (error) {
            if (error instanceof CvesException && error.getCode() === HttpCodeEnum.UNAUTHORIZED) {
                this.#dispatcher.dispatch(SessionEventEnum.SESSION_EXPIRED);
                return;
            }
            if (error instanceof CvesException && error.getCode() === HttpCodeEnum.NOT_FOUND) {
                this.#cveDetailView.renderErrors([]);
                this.#cveDetailView.renderNotFound();
            }
            else if (error instanceof CvesException) {
                this.#cveDetailView.renderErrors(error.getErrors());
            }
            else {
                console.error("GetCveController.invoke", error);
                this.#cveDetailView.renderErrors([SharedMessageEnum.UNEXPECTED_ERROR]);
            }
        }
        this.#dispatcher.dispatch(SharedEventEnum.SCREEN_RENDERED, { isAutoRefreshed: true });
    }
}
