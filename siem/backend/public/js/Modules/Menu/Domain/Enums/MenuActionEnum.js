/**
 * Acciones del submenu de Proyectos: van en el hash como ?do=<accion> y se ejecutan una sola vez, tras pintar la
 * pantalla (RunMenuActionController); despues se quitan del hash para que el auto-refresco no las repita.
 */
export const MenuActionEnum = Object.freeze({
    QUERY_KEY: "do",

    PROJECTS: "projects",
    CREATE_PROJECT: "create-project",
    CREATE_AGENT: "create-agent",
    CREATE_MONITOR: "create-monitor",
    // una accion de un proyecto cuando no hay ninguno: la lista de proyectos con el alta abierta y el aviso
    PICK_PROJECT: "pick-project",
});
