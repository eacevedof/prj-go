/**
 * Valores de los filtros de la tabla de monitores (los desplegables de MonitorsTableView y MonitorsFilterer). "" en
 * cualquiera = sin ese filtro; el ambito es SCOPE_ALL_AGENTS o el agent_uuid de un agente.
 */
export const MonitorsFilterEnum = Object.freeze({
    SCOPE_ALL_AGENTS: "all",
    ENABLED_YES: "1",
    ENABLED_NO: "0",
});
