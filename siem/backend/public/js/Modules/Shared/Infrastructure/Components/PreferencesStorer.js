// las mismas claves que lee el script del <head> de index.html (el tema se aplica antes de pintar)
const THEME_KEY = "siem-theme";
const SIDENAV_COLLAPSED_KEY = "siem-sidenav-collapsed";
const SIDENAV_COLLAPSED_YES = "1";
const SIDENAV_COLLAPSED_NO = "0";

/**
 * Preferencias de este navegador en localStorage (sobreviven a cerrar la pestaña): el tema elegido y el menu lateral
 * plegado. Como todo componente no captura: si el navegador bloquea localStorage el error sube al controller.
 */
export class PreferencesStorer {

    /**
     * @returns {PreferencesStorer}
     */
    static getInstance() {
        return new PreferencesStorer();
    }

    /**
     * @param {string} theme "light" | "dark"
     */
    saveTheme(theme) {
        localStorage.setItem(THEME_KEY, theme);
    }

    /**
     * @returns {boolean}
     */
    isSidenavCollapsed() {
        return localStorage.getItem(SIDENAV_COLLAPSED_KEY) === SIDENAV_COLLAPSED_YES;
    }

    /**
     * @param {boolean} isSidenavCollapsed
     */
    saveSidenavCollapsed(isSidenavCollapsed) {
        localStorage.setItem(SIDENAV_COLLAPSED_KEY, isSidenavCollapsed ? SIDENAV_COLLAPSED_YES : SIDENAV_COLLAPSED_NO);
    }
}
