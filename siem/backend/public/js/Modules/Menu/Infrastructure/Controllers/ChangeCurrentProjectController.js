import { ScreenEnum } from "/js/Modules/Shared/Domain/Enums/ScreenEnum.js";
import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";
import { NavigationView } from "/js/Modules/Shared/Infrastructure/Views/NavigationView.js";

import { MenuEventEnum } from "/js/Modules/Menu/Domain/Enums/MenuEventEnum.js";

/**
 * El proyecto elegido en el selector del menu: solo lo cambia quien lo elige (abrir el detalle de otro proyecto no lo
 * toca: autoseleccionar llevaba a crear cosas en el proyecto equivocado). Se guarda en la pestaña para que sobreviva a
 * recargar y, si se esta viendo el detalle de otro proyecto, se va al elegido.
 */
export class ChangeCurrentProjectController {

    #sessionStorer;
    #subscriber;
    #navigationView;

    constructor() {
        this.#sessionStorer = SessionStorer.getInstance();
        this.#subscriber = Subscriber.getInstance();
        this.#navigationView = NavigationView.getInstance();
    }

    /**
     * @returns {ChangeCurrentProjectController}
     */
    static getInstance() {
        return new ChangeCurrentProjectController();
    }

    init() {
        this.#subscriber.subscribe(MenuEventEnum.CURRENT_PROJECT_CHANGED, (request) => this.invoke(request));
    }

    /**
     * @param {{projectUuid: string}} request
     */
    invoke(request) {
        this.#store(request.projectUuid);
        const route = this.#navigationView.getRoute();
        if (route.screen !== ScreenEnum.PROJECT_DETAIL || !request.projectUuid || route.pathParam === request.projectUuid) return;

        this.#navigationView.goToHash(this.#navigationView.getProjectDetailHash(request.projectUuid));
    }

    #store(projectUuid) {
        try {
            this.#sessionStorer.saveCurrentProjectUuid(projectUuid);
        }
        catch (error) {
            // sin sessionStorage el proyecto elegido vale hasta recargar
        }
    }
}
