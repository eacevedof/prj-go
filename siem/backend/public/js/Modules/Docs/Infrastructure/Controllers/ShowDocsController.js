import { ScreenEnum } from "/js/Modules/Shared/Domain/Enums/ScreenEnum.js";
import { SharedEventEnum } from "/js/Modules/Shared/Domain/Enums/SharedEventEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

/**
 * Documentacion (#/docs): html fijo en index.html, sin pedir nada a la API. Solo cierra el pintado (SCREEN_RENDERED
 * sin auto-refresco) para que la barra diga "sin refresco" y no quede programado el de la pantalla anterior.
 */
export class ShowDocsController {

    #dispatcher;
    #subscriber;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#subscriber = Subscriber.getInstance();
    }

    /**
     * @returns {ShowDocsController}
     */
    static getInstance() {
        return new ShowDocsController();
    }

    init() {
        this.#subscriber.subscribe(SharedEventEnum.SCREEN_REQUESTED, (request) => {
            if (request.screen !== ScreenEnum.DOCS) return;
            this.invoke();
        });
    }

    invoke() {
        this.#dispatcher.dispatch(SharedEventEnum.SCREEN_RENDERED, { isAutoRefreshed: false });
    }
}
