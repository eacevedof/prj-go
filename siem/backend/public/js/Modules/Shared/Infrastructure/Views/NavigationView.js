import { BreadcrumbsTextEnum } from "/js/Modules/Shared/Domain/Enums/BreadcrumbsTextEnum.js";
import { EventsHashKeyEnum } from "/js/Modules/Shared/Domain/Enums/EventsHashKeyEnum.js";
import { RouteHashEnum } from "/js/Modules/Shared/Domain/Enums/RouteHashEnum.js";
import { ScreenEnum } from "/js/Modules/Shared/Domain/Enums/ScreenEnum.js";
import { SharedEventEnum } from "/js/Modules/Shared/Domain/Enums/SharedEventEnum.js";
import { SharedTextEnum } from "/js/Modules/Shared/Domain/Enums/SharedTextEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";

const CSS_HIDDEN = "hidden";
const CSS_ACTIVE = "is-active";
// migas de cada pantalla al entrar en ella (el detalle de un proyecto las completa con su nombre)
const BREADCRUMBS_BY_SCREEN = Object.freeze({
    [ScreenEnum.DASHBOARD]: Object.freeze([{ label: BreadcrumbsTextEnum.PROJECTS }]),
    [ScreenEnum.PROJECT_DETAIL]: Object.freeze([
        { label: BreadcrumbsTextEnum.PROJECTS, hash: RouteHashEnum.PROJECTS },
        { label: BreadcrumbsTextEnum.PROJECT_LOADING },
    ]),
    [ScreenEnum.EVENTS]: Object.freeze([{ label: BreadcrumbsTextEnum.EVENTS }]),
    [ScreenEnum.AGENTS]: Object.freeze([{ label: BreadcrumbsTextEnum.AGENTS }]),
    [ScreenEnum.MONITORS]: Object.freeze([{ label: BreadcrumbsTextEnum.MONITORS }]),
    [ScreenEnum.CVES]: Object.freeze([{ label: BreadcrumbsTextEnum.CVES }]),
    [ScreenEnum.CVE_DETAIL]: Object.freeze([
        { label: BreadcrumbsTextEnum.CVES, hash: RouteHashEnum.CVES },
        { label: BreadcrumbsTextEnum.PROJECT_LOADING },
    ]),
    [ScreenEnum.DOWNLOADS]: Object.freeze([{ label: BreadcrumbsTextEnum.DOWNLOADS }]),
    [ScreenEnum.DOCS]: Object.freeze([{ label: BreadcrumbsTextEnum.DOCS }]),
});
// el detalle de un proyecto cuelga de la portada: su enlace del menu sigue marcado
const NAV_SCREEN_BY_SCREEN = Object.freeze({
    [ScreenEnum.DASHBOARD]: ScreenEnum.DASHBOARD,
    [ScreenEnum.PROJECT_DETAIL]: ScreenEnum.DASHBOARD,
    [ScreenEnum.EVENTS]: ScreenEnum.EVENTS,
    [ScreenEnum.AGENTS]: ScreenEnum.AGENTS,
    [ScreenEnum.MONITORS]: ScreenEnum.MONITORS,
    [ScreenEnum.CVES]: ScreenEnum.CVES,
    [ScreenEnum.CVE_DETAIL]: ScreenEnum.CVES,
    [ScreenEnum.DOWNLOADS]: ScreenEnum.DOWNLOADS,
    [ScreenEnum.DOCS]: ScreenEnum.DOCS,
});
// en el armazon (#div-app): con sesion se ven carril, menu y barra (LayoutView pinta el resto)
const CSS_SIGNED_IN = "is-signed-in";

/**
 * Menu y router por hash: #/events?... (visor, la de entrada), #/projects (lista), #/projects/<project_uuid>
 * (detalle), #/agents y #/monitors (todos los
 * de todos los proyectos), #/downloads (binarios del agente), #/docs. Cada pantalla es una section con data-screen; solo se ve la del
 * hash y solo con sesion (show/hide). Pintarla es cosa de su controller: aqui solo se pide (SCREEN_REQUESTED). Marca el
 * enlace activo en el carril de iconos y en el menu lateral (los dos con data-screen). Tambien las migas de pan y el
 * titulo de la pagina (su ultima miga): las de cada pantalla al entrar; quien sepa mas (el detalle de un proyecto, su
 * nombre) las completa con renderBreadcrumbs. Una sola instancia: guarda las referencias al DOM y la ultima ruta pintada.
 */
export class NavigationView {

    static #instance = null;

    #dispatcher;
    #htmler;
    #textFormatter;
    #elements = {};
    #isVisible = false;
    // "pantalla/pathParam" de la ultima ruta pintada: el auto-refresco de la misma no resetea las migas
    #lastRouteKey = "";

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
    }

    /**
     * @returns {NavigationView}
     */
    static getInstance() {
        NavigationView.#instance ??= new NavigationView();
        return NavigationView.#instance;
    }

    init() {
        this.#elements = {
            divApp: document.getElementById("div-app"),
            navScreens: document.getElementById("nav-screens"),
            screenLinks: [...document.querySelectorAll("a[data-screen]")],
            screens: [...document.querySelectorAll("section[data-screen]")],
            spanRefreshInfo: document.getElementById("span-refresh-info"),
            navBreadcrumbs: document.getElementById("nav-breadcrumbs"),
            h1PageTitle: document.getElementById("h1-page-title"),
        };
        this.#elements.navBreadcrumbs.setAttribute("aria-label", BreadcrumbsTextEnum.ARIA_LABEL);
        window.addEventListener("hashchange", () => this.renderCurrentScreen());
        // la ultima miga y el titulo enlazan a la propia pantalla: el mismo hash no da hashchange, se repinta a mano
        [this.#elements.navBreadcrumbs, this.#elements.h1PageTitle].forEach((element) => element.addEventListener("click", (event) => {
            if (!event.target.closest("a[data-refresh]")) return;
            event.preventDefault();
            this.renderCurrentScreen();
        }));
    }

    /**
     * Con sesion: menu visible y la pantalla del hash (o la de por defecto).
     */
    show() {
        this.#isVisible = true;
        this.#elements.divApp.classList.add(CSS_SIGNED_IN);
        this.#elements.navScreens.classList.remove(CSS_HIDDEN);
        this.renderCurrentScreen();
    }

    hide() {
        this.#isVisible = false;
        this.#elements.divApp.classList.remove(CSS_SIGNED_IN);
        this.#elements.navScreens.classList.add(CSS_HIDDEN);
        this.#elements.screens.forEach((screen) => screen.classList.add(CSS_HIDDEN));
        this.#elements.spanRefreshInfo.textContent = "";
        this.#elements.navBreadcrumbs.classList.add(CSS_HIDDEN);
        this.#elements.h1PageTitle.textContent = "";
        this.#lastRouteKey = "";
    }

    /**
     * @returns {{screen: string, pathParam: string, query: Object}} la ruta del hash actual (ver #getRoute)
     */
    getRoute() {
        return this.#getRoute();
    }

    /**
     * Migas de la pantalla visible: todas enlazan; la ultima (donde se esta), que es tambien el titulo de la pagina, enlaza
     * a si misma para refrescar, igual que el titulo.
     * Delante va siempre "GoSiem", como la raiz de las migas de Oscar.
     * @param {{label: string, hash?: string}[]} breadcrumbs
     */
    renderBreadcrumbs(breadcrumbs) {
        const h = this.#htmler;
        const pageTitle = breadcrumbs.at(-1)?.label ?? "";
        const refreshLink = (label) => `<a href="${h.getEscaped(window.location.hash || "#")}" data-refresh>${h.getEscaped(label)}</a>`;
        this.#elements.h1PageTitle.innerHTML = pageTitle ? refreshLink(pageTitle) : "";
        const rootedBreadcrumbs = breadcrumbs.length ? [{ label: BreadcrumbsTextEnum.ROOT, hash: RouteHashEnum.EVENTS }, ...breadcrumbs] : [];
        const lastPosition = rootedBreadcrumbs.length - 1;
        this.#elements.navBreadcrumbs.innerHTML = `<ol>${rootedBreadcrumbs.map((breadcrumb, position) => {
            if (position === lastPosition) return `<li aria-current="page">${refreshLink(breadcrumb.label)}</li>`;
            if (!breadcrumb.hash) return `<li>${h.getEscaped(breadcrumb.label)}</li>`;
            return `<li><a href="${h.getEscaped(breadcrumb.hash)}">${h.getEscaped(breadcrumb.label)}</a></li>`;
        }).join("")}</ol>`;
        this.#elements.navBreadcrumbs.classList.toggle(CSS_HIDDEN, breadcrumbs.length === 0);
    }

    /**
     * Muestra la section del hash, marca su enlace y pide a su controller que la pinte (tambien en cada refresco y
     * despues de un alta o una baja).
     */
    renderCurrentScreen() {
        if (!this.#isVisible) return;

        const route = this.#getRoute();
        this.#elements.screens.forEach((screen) => screen.classList.toggle(CSS_HIDDEN, screen.dataset.screen !== route.screen));
        this.#elements.screenLinks.forEach((link) => link.classList.toggle(CSS_ACTIVE, link.dataset.screen === NAV_SCREEN_BY_SCREEN[route.screen]));
        const routeKey = `${route.screen}/${route.pathParam}`;
        if (routeKey !== this.#lastRouteKey) {
            this.#lastRouteKey = routeKey;
            this.renderBreadcrumbs(BREADCRUMBS_BY_SCREEN[route.screen] ?? []);
        }
        this.#dispatcher.dispatch(SharedEventEnum.SCREEN_REQUESTED, route);
    }

    /**
     * Ir a otra pantalla. Con el mismo hash no hay hashchange: se repinta igual.
     * @param {string} hash p. ej. "#/projects" o "#/events?severity=error"
     */
    goToHash(hash) {
        if (window.location.hash === hash) {
            this.renderCurrentScreen();
            return;
        }
        window.location.hash = hash;
    }

    /**
     * Tras un alta que puede ser en otro proyecto (agente, monitor): si ya se esta en el detalle de ese proyecto se
     * repinta; si no, se va a el.
     * @param {string} projectUuid
     */
    goToProjectDetail(projectUuid) {
        const route = this.#getRoute();
        if (route.screen === ScreenEnum.PROJECT_DETAIL && route.pathParam === projectUuid) {
            this.renderCurrentScreen();
            return;
        }
        this.goToHash(this.getProjectDetailHash(projectUuid));
    }

    /**
     * @param {string} projectUuid
     * @returns {string} "#/projects/<project_uuid>"
     */
    getProjectDetailHash(projectUuid) {
        return `${RouteHashEnum.PROJECTS}/${encodeURIComponent(projectUuid)}`;
    }

    /**
     * El visor de eventos ya filtrado por proyecto, agente y fuente (los vacios no van al hash).
     * @param {{projectUuid?: string, agentUuid?: string, sourceName?: string}} eventsFilters
     * @returns {string} "#/events?project_uuid=...&agent_uuid=...&source_name=..."
     */
    getEventsHash(eventsFilters) {
        const query = new URLSearchParams(Object.entries({
            [EventsHashKeyEnum.PROJECT_UUID]: eventsFilters.projectUuid,
            [EventsHashKeyEnum.AGENT_UUID]: eventsFilters.agentUuid,
            [EventsHashKeyEnum.SOURCE_NAME]: eventsFilters.sourceName,
        }).filter(([, value]) => value)).toString();
        return query ? `${RouteHashEnum.EVENTS}?${query}` : RouteHashEnum.EVENTS;
    }

    /**
     * @param {string} cveId CVE-... o id OSV
     * @returns {string} "#/cves/<cve_id>" (la ficha de una CVE)
     */
    getCveDetailHash(cveId) {
        return `${RouteHashEnum.CVES}/${encodeURIComponent(cveId)}`;
    }

    /**
     * Quita un parametro del hash sin navegar (history.replaceState: no hay hashchange ni se repinta):
     * "#/projects/x?do=agents&y=1" -> "#/projects/x?y=1"; sin otros parametros, sin "?".
     * @param {string} queryKey
     */
    removeQueryParam(queryKey) {
        const [hashPath, queryString = ""] = window.location.hash.split("?");
        const query = new URLSearchParams(queryString);
        query.delete(queryKey);
        const remainingQuery = query.toString();
        const url = `${window.location.pathname}${window.location.search}${hashPath}${remainingQuery ? `?${remainingQuery}` : ""}`;
        history.replaceState(history.state, "", url);
    }

    /**
     * @param {string} renderedAt "YYYY-MM-DD HH:MM:SS" UTC del ultimo pintado
     * @param {number} intervalSeconds cada cuanto se repinta sola
     */
    renderAutoRefreshInfo(renderedAt, intervalSeconds) {
        this.#elements.spanRefreshInfo.textContent = this.#textFormatter.getFormatted(SharedTextEnum.REFRESH_INFO_AUTO, renderedAt, intervalSeconds);
    }

    /**
     * @param {string} renderedAt "YYYY-MM-DD HH:MM:SS" UTC del ultimo pintado; la pantalla no se repinta sola
     */
    renderRefreshOffInfo(renderedAt) {
        this.#elements.spanRefreshInfo.textContent = this.#textFormatter.getFormatted(SharedTextEnum.REFRESH_INFO_OFF, renderedAt);
    }

    /**
     * "#/projects/abc?x=1" -> {screen: "projects", pathParam: "abc", query: {x: "1"}}; "#/projects" a secas -> la lista
     * (dashboard); hash vacio o desconocido -> la de entrada (eventos).
     * @returns {{screen: string, pathParam: string, query: Object}}
     */
    #getRoute() {
        const [path, queryString = ""] = window.location.hash.replace(/^#\/?/, "").split("?");
        const [firstSegment = "", pathParam = ""] = path.split("/").map((segment) => decodeURIComponent(segment));
        const isKnownScreen = Object.values(ScreenEnum).includes(firstSegment);
        const isProjectsList = firstSegment === ScreenEnum.PROJECT_DETAIL && pathParam === "";
        const isCvesList = firstSegment === ScreenEnum.CVE_DETAIL && pathParam === "";
        let screen = isKnownScreen ? firstSegment : ScreenEnum.DEFAULT;
        if (isProjectsList) screen = ScreenEnum.DASHBOARD;
        if (isCvesList) screen = ScreenEnum.CVES;
        return {
            screen,
            pathParam,
            query: Object.fromEntries(new URLSearchParams(queryString)),
        };
    }
}
