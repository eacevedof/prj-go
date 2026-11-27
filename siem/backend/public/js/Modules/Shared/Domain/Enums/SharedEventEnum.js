export const SharedEventEnum = Object.freeze({
    // {screen, pathParam, query}: la url (hash) pide una pantalla; el controller de esa pantalla la pinta
    SCREEN_REQUESTED: "shared.screen-requested",
    // {isAutoRefreshed, intervalSeconds?}: la pantalla ya esta pintada; RefreshScreenController programa el siguiente
    // repintado (sin intervalSeconds, el de RefreshEnum)
    SCREEN_RENDERED: "shared.screen-rendered",
    // {theme}: se cambio el tema con el boton de la barra (LayoutView); SaveLayoutPreferencesController lo recuerda
    THEME_CHANGED: "shared.theme-changed",
    // {isSidenavCollapsed}: se plego o desplego el menu lateral (LayoutView); SaveLayoutPreferencesController lo recuerda
    SIDENAV_COLLAPSED_CHANGED: "shared.sidenav-collapsed-changed",
});
