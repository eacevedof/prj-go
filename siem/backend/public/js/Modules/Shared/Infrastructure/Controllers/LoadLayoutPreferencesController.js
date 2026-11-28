import { PreferencesStorer } from "/js/Modules/Shared/Infrastructure/Components/PreferencesStorer.js";
import { LayoutView } from "/js/Modules/Shared/Infrastructure/Views/LayoutView.js";

/**
 * Al arrancar, el menu lateral plegado o no segun lo dejo este navegador (el tema ya lo aplica el script del <head>,
 * antes de pintar). Sin localStorage (modo privado, bloqueado) el menu sale desplegado.
 */
export class LoadLayoutPreferencesController {

    #preferencesStorer;
    #layoutView;

    constructor() {
        this.#preferencesStorer = PreferencesStorer.getInstance();
        this.#layoutView = LayoutView.getInstance();
    }

    /**
     * @returns {LoadLayoutPreferencesController}
     */
    static getInstance() {
        return new LoadLayoutPreferencesController();
    }

    init() {
        this.invoke();
    }

    invoke() {
        try {
            if (this.#preferencesStorer.isSidenavCollapsed()) {
                this.#layoutView.renderSidenavCollapsed();
                return;
            }
            this.#layoutView.renderSidenavExpanded();
        }
        catch (error) {
            this.#layoutView.renderSidenavExpanded();
        }
    }
}
