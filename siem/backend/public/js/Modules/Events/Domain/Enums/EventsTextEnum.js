/**
 * Textos del camino feliz del visor de eventos (los ve una persona: en español). {0} lo rellena la vista.
 */
export const EventsTextEnum = Object.freeze({
    // resumen de los filtros multiples Proyecto / Agente / Monitor: nada marcado, o cuantos
    ALL_PROJECTS: "Todos los proyectos",
    ALL_AGENTS: "Todos los agentes",
    ALL_MONITORS: "Todos los monitores",
    N_PROJECTS: "{0} proyectos",
    N_AGENTS: "{0} agentes",
    N_MONITORS: "{0} monitores",
    NO_OPTIONS: "Ninguno con lo marcado arriba",
    MONITOR_OPTION: "{0} ({1})",
    // monitor de "todos los agentes" de su proyecto
    MONITOR_OPTION_ALL_AGENTS: "{0} ({1} · todos los agentes)",
    // paginador de enlaces (arriba y abajo de la tabla) y su estado de carga
    PAGER_PREVIOUS: "← anteriores",
    PAGER_NEXT: "siguientes →",
    PAGER_PAGE: "página {0}",
    PAGER_LOADING: "cargando…",
    // + / − de las facetas y del desplegable de un evento
    FILTER_INCLUDE_TITLE: "Añadir como filtro: solo este valor",
    FILTER_EXCLUDE_TITLE: "Añadir como filtro: todo menos este valor",
    // columnas del listado elegidas desde el desplegable de un evento (como en Discover)
    COLUMN_ADD_TITLE: "Añadir como columna del listado",
    COLUMN_REMOVE_TITLE: "Quitar la columna del listado",
    COLUMN_MOVE_LEFT_TITLE: "Mover la columna a la izquierda",
    COLUMN_MOVE_RIGHT_TITLE: "Mover la columna a la derecha",
    COLUMNS_RESET: "Volver a las columnas de siempre",
    HISTOGRAM_HINT: "Pasa por una barra para ver su tramo; haz clic para acotar el rango a ese tramo.",
});
