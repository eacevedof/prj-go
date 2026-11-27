/**
 * Pantallas de la SPA: el valor es el data-screen de su section. El hash elige la pantalla por su primer tramo:
 * #/events?... (visor, la de entrada), #/projects (lista de proyectos = DASHBOARD), #/projects/<uuid> (detalle =
 * PROJECT_DETAIL), #/agents y #/monitors (todos los de todos los proyectos), #/downloads, #/docs. "#/" o un tramo desconocido = DEFAULT.
 */
export const ScreenEnum = Object.freeze({
    DASHBOARD: "dashboard",
    PROJECT_DETAIL: "projects",
    AGENTS: "agents",
    MONITORS: "monitors",
    // #/cves es el listado (CVES) y #/cves/<cve_id> la ficha (CVE_DETAIL), como proyectos
    CVES: "cve-list",
    CVE_DETAIL: "cves",
    EVENTS: "events",
    DOWNLOADS: "downloads",
    DOCS: "docs",

    DEFAULT: "events",
});
