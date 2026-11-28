import { RouteHashEnum } from "/js/Modules/Shared/Domain/Enums/RouteHashEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";
import { NavigationView } from "/js/Modules/Shared/Infrastructure/Views/NavigationView.js";

import { ProjectOptionsFilterer } from "/js/Modules/Projects/Domain/Services/ProjectOptionsFilterer.js";

import { MenuActionEnum } from "/js/Modules/Menu/Domain/Enums/MenuActionEnum.js";
import { MenuEventEnum } from "/js/Modules/Menu/Domain/Enums/MenuEventEnum.js";
import { MenuTextEnum } from "/js/Modules/Menu/Domain/Enums/MenuTextEnum.js";

const CSS_HIDDEN = "hidden";
const CSS_SELECTED = "is-selected";
const CSS_EMPTY = "is-empty";
// las altas que abren su modal en la pantalla en la que se esta (sin navegar)
const IN_PLACE_MENU_ACTIONS = Object.freeze([MenuActionEnum.CREATE_PROJECT, MenuActionEnum.CREATE_AGENT, MenuActionEnum.CREATE_MONITOR]);

/**
 * Menu lateral: el selector de proyecto con buscador (lista A->Z; nunca se autoselecciona: solo vale lo que se elige)
 * y los enlaces de accion (los de Gestion y los del "Crear" de la barra, todos con data-menu-action). Con proyecto
 * elegido, Agentes y Monitores van a su detalle. "Crear proyecto / agente / monitor" abren su modal en la pantalla en
 * la que se esta (CREATE_REQUESTED, sin navegar); sus href quedan para abrir en otra pestaña y, sin proyectos, para ir
 * a crear uno. Al pie, la version del backend. Una sola instancia: guarda las referencias al DOM y el proyecto elegido.
 */
export class MenuView {

    static #instance = null;

    #projectOptionsFilterer;
    #dispatcher;
    #htmler;
    #textFormatter;
    #navigationView;
    #elements = {};
    // {projectUuid, projectName}[] ordenados por nombre
    #projectOptions = [];
    #currentProjectUuid = "";

    constructor() {
        this.#projectOptionsFilterer = ProjectOptionsFilterer.getInstance();
        this.#dispatcher = Dispatcher.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#navigationView = NavigationView.getInstance();
    }

    /**
     * @returns {MenuView}
     */
    static getInstance() {
        MenuView.#instance ??= new MenuView();
        return MenuView.#instance;
    }

    init() {
        this.#elements = {
            detailsNavProject: document.getElementById("details-nav-project"),
            summaryNavProject: document.getElementById("summary-nav-project"),
            inputNavProjectSearch: document.getElementById("input-nav-project-search"),
            ulNavProjects: document.getElementById("ul-nav-projects"),
            actionLinks: [...document.querySelectorAll("a[data-menu-action]")],
            strongAppVersion: document.getElementById("strong-app-version"),
            spanAppEnv: document.getElementById("span-app-env"),
        };
        this.#elements.inputNavProjectSearch.placeholder = MenuTextEnum.SEARCH_PROJECT;
        this.#elements.detailsNavProject.addEventListener("toggle", () => this.#onPickerToggle());
        this.#elements.inputNavProjectSearch.addEventListener("input", () => this.#renderProjectList());
        this.#elements.inputNavProjectSearch.addEventListener("keydown", (event) => this.#onSearchKeydown(event));
        this.#elements.ulNavProjects.addEventListener("click", (event) => {
            const liProjectOption = event.target.closest("[data-project-uuid]");
            if (liProjectOption) this.#choose(liProjectOption.dataset.projectUuid);
        });
        document.addEventListener("click", (event) => {
            if (!this.#elements.detailsNavProject.contains(event.target)) this.#elements.detailsNavProject.open = false;
        });
        this.#elements.actionLinks.forEach((link) => link.addEventListener("click", (event) => this.#onActionLinkClick(event, link)));
        this.#renderSummary();
        this.#renderActionLinks();
    }

    /**
     * @returns {string} project_uuid elegido; "" si no se ha elegido ninguno
     */
    getCurrentProjectUuid() {
        return this.#currentProjectUuid;
    }

    /**
     * @param {{projectUuid: string, projectName: string}[]} projectOptions ya en orden A->Z (GetProjectOptionsService)
     * @param {string} currentProjectUuid el elegido antes (guardado en la pestaña); si ya no existe, ninguno
     */
    renderProjects(projectOptions, currentProjectUuid) {
        this.#projectOptions = projectOptions;
        this.#currentProjectUuid = this.#projectOptions.some((option) => option.projectUuid === currentProjectUuid) ? currentProjectUuid : "";
        this.#renderSummary();
        this.#renderProjectList();
        this.#renderActionLinks();
    }

    /**
     * @param {string} appVersion
     * @param {string} appEnv
     */
    renderVersion(appVersion, appEnv) {
        this.#elements.strongAppVersion.textContent = this.#textFormatter.getFormatted(MenuTextEnum.APP_VERSION, appVersion);
        this.#elements.spanAppEnv.textContent = appEnv ? this.#textFormatter.getFormatted(MenuTextEnum.APP_ENV, appEnv) : "";
    }

    reset() {
        this.renderProjects([], "");
        this.#elements.strongAppVersion.textContent = this.#textFormatter.getFormatted(MenuTextEnum.APP_VERSION, "");
        this.#elements.spanAppEnv.textContent = "";
    }

    #choose(projectUuid) {
        this.#currentProjectUuid = projectUuid;
        this.#elements.detailsNavProject.open = false;
        this.#renderSummary();
        this.#renderActionLinks();
        this.#dispatcher.dispatch(MenuEventEnum.CURRENT_PROJECT_CHANGED, { projectUuid });
    }

    /**
     * Al abrir: buscador vacio, con el foco, y la lista entera.
     */
    #onPickerToggle() {
        if (!this.#elements.detailsNavProject.open) return;
        this.#elements.inputNavProjectSearch.value = "";
        this.#renderProjectList();
        this.#elements.inputNavProjectSearch.focus();
    }

    /**
     * Enter elige el primero que se ve; Escape cierra sin cambiar nada.
     */
    #onSearchKeydown(event) {
        if (event.key === "Escape") {
            this.#elements.detailsNavProject.open = false;
            this.#elements.summaryNavProject.focus();
            return;
        }
        if (event.key !== "Enter") return;
        event.preventDefault();
        const firstItem = this.#elements.ulNavProjects.querySelector("[data-project-uuid]");
        if (firstItem) this.#choose(firstItem.dataset.projectUuid);
    }

    #renderSummary() {
        const currentProjectOption = this.#projectOptions.find((option) => option.projectUuid === this.#currentProjectUuid);
        const summary = this.#elements.summaryNavProject;
        summary.textContent = currentProjectOption?.projectName ?? (this.#projectOptions.length ? MenuTextEnum.PICK_PROJECT_PLACEHOLDER : MenuTextEnum.NO_PROJECTS);
        summary.classList.toggle(CSS_EMPTY, !currentProjectOption);
        summary.title = currentProjectOption?.projectName ?? MenuTextEnum.PICK_PROJECT_PLACEHOLDER;
    }

    /**
     * La lista filtrada por el buscador (sin tildes ni mayusculas), con el elegido marcado.
     */
    #renderProjectList() {
        const h = this.#htmler;
        const matches = this.#projectOptionsFilterer.getFiltered(this.#projectOptions, this.#elements.inputNavProjectSearch.value);
        this.#elements.ulNavProjects.innerHTML = matches.length
            ? matches.map((option) => `<li><button type="button" class="picker-option${option.projectUuid === this.#currentProjectUuid ? ` ${CSS_SELECTED}` : ""}"
                data-project-uuid="${h.getEscaped(option.projectUuid)}">${h.getEscaped(option.projectName)}</button></li>`).join("")
            : `<li class="picker-empty">${h.getEscaped(this.#projectOptions.length ? MenuTextEnum.NO_MATCHES : MenuTextEnum.NO_PROJECTS)}</li>`;
        this.#elements.inputNavProjectSearch.classList.toggle(CSS_HIDDEN, this.#projectOptions.length === 0);
    }

    /**
     * "Crear proyecto / agente / monitor" (menu, desplegable Crear y botones de las pantallas): el modal se abre en la
     * pantalla en la que se esta, sin navegar. Sin proyectos, agente y monitor siguen su enlace (a elegir o crear uno).
     * Clic con Ctrl/Cmd o central: el enlace normal.
     */
    #onActionLinkClick(event, link) {
        const menuAction = link.dataset.menuAction;
        if (!IN_PLACE_MENU_ACTIONS.includes(menuAction)) return;
        if (event.ctrlKey || event.metaKey || event.shiftKey || event.button !== 0) return;
        if (menuAction !== MenuActionEnum.CREATE_PROJECT && this.#projectOptions.length === 0) return;

        event.preventDefault();
        link.closest("details")?.removeAttribute("open");
        this.#dispatcher.dispatch(MenuEventEnum.CREATE_REQUESTED, { menuAction, projectUuid: this.#currentProjectUuid });
    }

    /**
     * Cada enlace de accion a su hash segun haya proyecto elegido (ver el comentario de la clase).
     */
    #renderActionLinks() {
        this.#elements.actionLinks.forEach((link) => {
            link.href = this.#getActionHash(link.dataset.menuAction);
        });
    }

    #getActionHash(menuAction) {
        const projectUuid = this.#currentProjectUuid;
        const doParam = `?${MenuActionEnum.QUERY_KEY}=`;
        const hasProjects = this.#projectOptions.length > 0;
        const projectDetailHash = projectUuid ? this.#navigationView.getProjectDetailHash(projectUuid) : "";
        switch (menuAction) {
            case MenuActionEnum.PROJECTS:
                return RouteHashEnum.PROJECTS;
            case MenuActionEnum.CREATE_PROJECT:
                return `${RouteHashEnum.PROJECTS}${doParam}${MenuActionEnum.CREATE_PROJECT}`;
            case MenuActionEnum.CREATE_AGENT:
                if (projectDetailHash) return `${projectDetailHash}${doParam}${menuAction}`;
                return hasProjects ? RouteHashEnum.DOWNLOADS : `${RouteHashEnum.PROJECTS}${doParam}${MenuActionEnum.PICK_PROJECT}`;
            case MenuActionEnum.CREATE_MONITOR:
                if (projectDetailHash) return `${projectDetailHash}${doParam}${menuAction}`;
                return `${RouteHashEnum.PROJECTS}${doParam}${hasProjects ? MenuActionEnum.CREATE_MONITOR : MenuActionEnum.PICK_PROJECT}`;
            default:
                return RouteHashEnum.PROJECTS;
        }
    }
}
