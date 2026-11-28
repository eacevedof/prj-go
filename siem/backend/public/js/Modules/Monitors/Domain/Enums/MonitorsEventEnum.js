export const MonitorsEventEnum = Object.freeze({
    // {projectUuid, ...campos del formulario}
    CREATE_MONITOR_REQUESTED: "monitors.create-monitor-requested",
    // {monitorUuid, ...campos del formulario}: editar, o activar/desactivar desde la tabla
    UPDATE_MONITOR_REQUESTED: "monitors.update-monitor-requested",
    // {monitor}: "Editar" de la tabla (MonitorsTableView); UpdateMonitorController abre el modal con ese monitor
    EDIT_MONITOR_REQUESTED: "monitors.edit-monitor-requested",
    // {monitorUuid}: ya confirmado en la tabla (segundo clic)
    DELETE_MONITOR_REQUESTED: "monitors.delete-monitor-requested",
    // {monitors}: llego la lista del proyecto (ListMonitorsController); FilterMonitorsController pinta la tabla
    MONITORS_LISTED: "monitors.monitors-listed",
    // {filters: {monitorText, monitorScope, monitorType, monitorEnabled}}: cambio un filtro de la tabla (en el front)
    MONITORS_FILTERS_CHANGED: "monitors.monitors-filters-changed",
    // {filters: {monitorText, monitorType, monitorEnabled}}: cambio un filtro de la pantalla Monitores (todos los proyectos)
    ALL_MONITORS_FILTERS_CHANGED: "monitors.all-monitors-filters-changed",
    // {monitors}: llego la lista de la pantalla Monitores (ListAllMonitorsController); FilterAllMonitorsController la pinta
    ALL_MONITORS_LISTED: "monitors.all-monitors-listed",
});
