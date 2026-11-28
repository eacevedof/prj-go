/**
 * Parametros del hash del visor de eventos (#/events?project_uuid=...&agent_uuid=...&source_name=...) con los que otras
 * pantallas enlazan a sus eventos (NavigationView.getEventsHash). Son los mismos campos de filtro de la API: Events
 * (EventFilterFieldEnum) puede referenciarlos.
 */
export const EventsHashKeyEnum = Object.freeze({
    PROJECT_UUID: "project_uuid",
    AGENT_UUID: "agent_uuid",
    SOURCE_NAME: "source_name",
});
