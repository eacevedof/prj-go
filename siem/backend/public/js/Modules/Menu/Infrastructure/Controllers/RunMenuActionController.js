import { ScreenEnum } from "/js/Modules/Shared/Domain/Enums/ScreenEnum.js";
import { SharedEventEnum } from "/js/Modules/Shared/Domain/Enums/SharedEventEnum.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";
import { NavigationView } from "/js/Modules/Shared/Infrastructure/Views/NavigationView.js";

import { ProjectFormView } from "/js/Modules/Projects/Infrastructure/Views/ProjectFormView.js";
import { ProjectsTableView } from "/js/Modules/Projects/Infrastructure/Views/ProjectsTableView.js";

import { AgentFormView } from "/js/Modules/Agents/Infrastructure/Views/AgentFormView.js";

import { MonitorFormDialogView } from "/js/Modules/Monitors/Infrastructure/Views/MonitorFormDialogView.js";

import { MenuActionEnum } from "/js/Modules/Menu/Domain/Enums/MenuActionEnum.js";
import { MenuEventEnum } from "/js/Modules/Menu/Domain/Enums/MenuEventEnum.js";
import { MenuTextEnum } from "/js/Modules/Menu/Domain/Enums/MenuTextEnum.js";

// en que pantallas tiene sentido cada accion: en otra, se ignora. Crear monitor sin proyecto elegido se abre en la
// lista de proyectos (modal con desplegable de proyecto)
const SCREENS_BY_MENU_ACTION = Object.freeze({
    [MenuActionEnum.CREATE_PROJECT]: Object.freeze([ScreenEnum.DASHBOARD]),
    [MenuActionEnum.PICK_PROJECT]: Object.freeze([ScreenEnum.DASHBOARD]),
    [MenuActionEnum.CREATE_AGENT]: Object.freeze([ScreenEnum.PROJECT_DETAIL]),
    [MenuActionEnum.CREATE_MONITOR]: Object.freeze([ScreenEnum.PROJECT_DETAIL, ScreenEnum.DASHBOARD]),
});

/**
 * Las acciones del submenu de Proyectos (?do=<accion> en el hash): se apuntan al pedir la pantalla
 * (SCREEN_REQUESTED) y se ejecutan una sola vez cuando ya esta pintada (SCREEN_RENDERED): abrir el formulario de alta
 * de proyecto o de agente, el modal de monitor para todos los agentes, bajar a agentes o a monitores, o el aviso de
 * elegir proyecto. Despues se quita ?do= del hash con history.replaceState (sin hashchange): el auto-refresco repinta
 * la misma pantalla sin repetirla. Orquesta vistas de Projects, Agents y Monitors: el menu es transversal.
 */
export class RunMenuActionController {

    #subscriber;
    #navigationView;
    #projectFormView;
    #projectsTableView;
    #agentFormView;
    #monitorFormDialogView;
    // {menuAction, screen} apuntada al pedir la pantalla; null = nada pendiente
    #pendingAction = null;

    constructor() {
        this.#subscriber = Subscriber.getInstance();
        this.#navigationView = NavigationView.getInstance();
        this.#projectFormView = ProjectFormView.getInstance();
        this.#projectsTableView = ProjectsTableView.getInstance();
        this.#agentFormView = AgentFormView.getInstance();
        this.#monitorFormDialogView = MonitorFormDialogView.getInstance();
    }

    /**
     * @returns {RunMenuActionController}
     */
    static getInstance() {
        return new RunMenuActionController();
    }

    init() {
        this.#subscriber.subscribe(SharedEventEnum.SCREEN_REQUESTED, (route) => {
            const menuAction = route.query?.[MenuActionEnum.QUERY_KEY] ?? "";
            this.#pendingAction = menuAction ? { menuAction, screen: route.screen } : null;
        });
        this.#subscriber.subscribe(SharedEventEnum.SCREEN_RENDERED, () => this.invoke());
        this.#subscriber.subscribe(MenuEventEnum.CREATE_REQUESTED, (request) => this.#openCreateInPlace(request));
    }

    /**
     * "Crear proyecto / agente / monitor" desde cualquier pantalla: su modal, ahi mismo (sin navegar). En el detalle
     * de un proyecto, el monitor es para todos sus agentes; fuera, con el desplegable en el proyecto del menu.
     * @param {{menuAction: string, projectUuid: string}} request
     */
    #openCreateInPlace(request) {
        this.#openCreateDialog(request.menuAction, this.#navigationView.getRoute().screen, request.projectUuid);
    }

    invoke() {
        if (!this.#pendingAction) return;

        const { menuAction, screen } = this.#pendingAction;
        this.#pendingAction = null;
        this.#navigationView.removeQueryParam(MenuActionEnum.QUERY_KEY);
        if (!SCREENS_BY_MENU_ACTION[menuAction]?.includes(screen)) return;

        if (menuAction === MenuActionEnum.PICK_PROJECT) {
            this.#projectsTableView.renderMessage(MenuTextEnum.PICK_PROJECT);
            this.#projectFormView.openCreate();
            return;
        }
        this.#openCreateDialog(menuAction, screen);
    }

    /**
     * El modal de alta de cada accion, en la pantalla en la que se esta. En el detalle de un proyecto el monitor es para
     * todos sus agentes; fuera, con el desplegable de proyecto (en el del menu, si lo hay).
     * @param {string} menuAction MenuActionEnum.CREATE_*
     * @param {string} screen la pantalla visible (ScreenEnum)
     * @param {string} projectUuid el proyecto elegido en el menu ("" = ninguno)
     */
    #openCreateDialog(menuAction, screen, projectUuid = "") {
        switch (menuAction) {
            case MenuActionEnum.CREATE_PROJECT:
                this.#projectFormView.openCreate();
                return;
            case MenuActionEnum.CREATE_AGENT:
                this.#agentFormView.openCreate(projectUuid);
                return;
            case MenuActionEnum.CREATE_MONITOR:
                if (screen === ScreenEnum.PROJECT_DETAIL) {
                    this.#monitorFormDialogView.openCreateDialogForAllAgents();
                    return;
                }
                this.#monitorFormDialogView.openCreateDialogForAnyProject(projectUuid);
        }
    }
}
