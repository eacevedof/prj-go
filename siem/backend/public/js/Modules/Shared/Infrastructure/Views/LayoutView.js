import { SharedEventEnum } from "/js/Modules/Shared/Domain/Enums/SharedEventEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";

const CSS_COLLAPSED = "is-sidenav-collapsed";
const CSS_MENU_OPEN = "is-menu-open";
const THEME_DARK = "dark";
const THEME_LIGHT = "light";
const DARK_MEDIA_QUERY = "(prefers-color-scheme: dark)";
// el mismo corte que el CSS (seccion 10): por debajo, carril y menu son un cajon
const WIDE_MEDIA_QUERY = "(min-width: 992px)";

/**
 * El armazon de la pagina (maqueta tipo Oscar): el boton de tema (claro <-> oscuro; hasta tocarlo, el del sistema),
 * plegar el menu lateral, el cajon del menu en estrecho (se cierra al navegar o al pulsar fuera) y el desplegable
 * "Crear" de la barra (se cierra al elegir). Tema y plegado los recuerdan los controllers de preferencias
 * (THEME_CHANGED, SIDENAV_COLLAPSED_CHANGED; el plegado guardado llega con renderSidenavCollapsed). No pinta datos ni
 * habla con la API. Una sola instancia: guarda las referencias al DOM.
 */
export class LayoutView {

    static #instance = null;

    #dispatcher;
    #elements = {};

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
    }

    /**
     * @returns {LayoutView}
     */
    static getInstance() {
        LayoutView.#instance ??= new LayoutView();
        return LayoutView.#instance;
    }

    init() {
        this.#elements = {
            divApp: document.getElementById("div-app"),
            buttonTheme: document.getElementById("button-theme"),
            buttonSidenavCollapse: document.getElementById("button-sidenav-collapse"),
            buttonMenuOpen: document.getElementById("button-menu-open"),
            detailsCreateMenu: document.getElementById("details-create-menu"),
        };
        this.#elements.buttonTheme.addEventListener("click", () => this.#onThemeClick());
        this.#elements.buttonSidenavCollapse.addEventListener("click", () => this.#onCollapseClick());
        this.#elements.buttonMenuOpen.addEventListener("click", () => this.#onMenuOpenClick());
        // el velo del cajon es el ::after de .app: su clic llega con target = la propia .app
        this.#elements.divApp.addEventListener("click", (event) => {
            if (event.target === this.#elements.divApp) this.#closeMenu();
        });
        this.#elements.detailsCreateMenu.addEventListener("click", (event) => {
            if (event.target.closest("a")) this.#elements.detailsCreateMenu.open = false;
        });
        document.addEventListener("click", (event) => {
            if (!this.#elements.detailsCreateMenu.contains(event.target)) this.#elements.detailsCreateMenu.open = false;
        });
        window.addEventListener("hashchange", () => this.#closeMenu());
    }

    // el plegado que dejo este navegador (LoadLayoutPreferencesController)
    renderSidenavCollapsed() {
        this.#elements.divApp.classList.add(CSS_COLLAPSED);
    }

    renderSidenavExpanded() {
        this.#elements.divApp.classList.remove(CSS_COLLAPSED);
    }

    /**
     * El boton de la barra: en ancho solo se ve con el menu plegado y lo despliega (el de plegar esta dentro del menu,
     * que desaparece al plegarlo); en estrecho abre el cajon.
     */
    #onMenuOpenClick() {
        if (window.matchMedia(WIDE_MEDIA_QUERY).matches) {
            this.#elements.divApp.classList.remove(CSS_COLLAPSED);
            this.#dispatcher.dispatch(SharedEventEnum.SIDENAV_COLLAPSED_CHANGED, { isSidenavCollapsed: false });
            return;
        }
        this.#elements.divApp.classList.add(CSS_MENU_OPEN);
    }

    #closeMenu() {
        this.#elements.divApp.classList.remove(CSS_MENU_OPEN);
    }

    /**
     * Pasa al contrario del tema que se ve ahora (el forzado o, si no hay, el del sistema).
     */
    #onThemeClick() {
        const root = document.documentElement;
        const isDarkNow = root.dataset.theme
            ? root.dataset.theme === THEME_DARK
            : window.matchMedia(DARK_MEDIA_QUERY).matches;
        const theme = isDarkNow ? THEME_LIGHT : THEME_DARK;
        root.dataset.theme = theme;
        this.#dispatcher.dispatch(SharedEventEnum.THEME_CHANGED, { theme });
    }

    #onCollapseClick() {
        const isSidenavCollapsed = this.#elements.divApp.classList.toggle(CSS_COLLAPSED);
        this.#dispatcher.dispatch(SharedEventEnum.SIDENAV_COLLAPSED_CHANGED, { isSidenavCollapsed });
    }
}
