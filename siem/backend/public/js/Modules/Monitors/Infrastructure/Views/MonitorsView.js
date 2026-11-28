import { MonitorFormDialogView } from "/js/Modules/Monitors/Infrastructure/Views/MonitorFormDialogView.js";
import { MonitorsTableView } from "/js/Modules/Monitors/Infrastructure/Views/MonitorsTableView.js";

/**
 * Transitoria: "Monitores" del detalle de un proyecto ya son dos vistas, MonitorsTableView (tabla y filtros) y
 * MonitorFormDialogView (modal de alta y edicion). Esta solo queda para quien aun la nombra fuera de Monitors (el
 * arranque, main.js, y el menu: LoadMenuController y RunMenuActionController): arranca las dos y pasa al modal lo que
 * le piden. Cuando esos usen las dos vistas, se borra.
 */
export class MonitorsView {

    static #instance = null;

    #monitorsTableView;
    #monitorFormDialogView;

    constructor() {
        this.#monitorsTableView = MonitorsTableView.getInstance();
        this.#monitorFormDialogView = MonitorFormDialogView.getInstance();
    }

    /**
     * @returns {MonitorsView}
     */
    static getInstance() {
        MonitorsView.#instance ??= new MonitorsView();
        return MonitorsView.#instance;
    }

    init() {
        this.#monitorsTableView.init();
        this.#monitorFormDialogView.init();
    }

    /**
     * @param {{projectUuid: string, projectName: string}[]} projectOptions
     */
    renderProjects(projectOptions) {
        this.#monitorFormDialogView.renderProjects(projectOptions);
    }

    openCreateDialogForAllAgents() {
        this.#monitorFormDialogView.openCreateDialogForAllAgents();
    }

    /**
     * @param {string} projectUuid el elegido en el menu; "" = ninguno
     */
    openCreateDialogForAnyProject(projectUuid = "") {
        this.#monitorFormDialogView.openCreateDialogForAnyProject(projectUuid);
    }
}
