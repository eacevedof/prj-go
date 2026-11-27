import { SharedEventEnum } from "/js/Modules/Shared/Domain/Enums/SharedEventEnum.js";
import { PreferencesStorer } from "/js/Modules/Shared/Infrastructure/Components/PreferencesStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

/**
 * Recuerda en este navegador lo que se cambia en el armazon (LayoutView): el tema y el menu lateral plegado. Sin
 * localStorage (modo privado, bloqueado) el cambio vale hasta recargar.
 */
export class SaveLayoutPreferencesController {

    #preferencesStorer;
    #subscriber;

    constructor() {
        this.#preferencesStorer = PreferencesStorer.getInstance();
        this.#subscriber = Subscriber.getInstance();
    }

    /**
     * @returns {SaveLayoutPreferencesController}
     */
    static getInstance() {
        return new SaveLayoutPreferencesController();
    }

    init() {
        this.#subscriber.subscribe(SharedEventEnum.THEME_CHANGED, (request) => this.#saveTheme(request));
        this.#subscriber.subscribe(SharedEventEnum.SIDENAV_COLLAPSED_CHANGED, (request) => this.#saveSidenavCollapsed(request));
    }

    /**
     * @param {{theme: string}} request
     */
    #saveTheme(request) {
        try {
            this.#preferencesStorer.saveTheme(String(request.theme ?? ""));
        }
        catch (error) {
            // sin localStorage el tema vale hasta recargar
        }
    }

    /**
     * @param {{isSidenavCollapsed: boolean}} request
     */
    #saveSidenavCollapsed(request) {
        try {
            this.#preferencesStorer.saveSidenavCollapsed(request.isSidenavCollapsed === true);
        }
        catch (error) {
            // sin localStorage el plegado vale hasta recargar
        }
    }
}
