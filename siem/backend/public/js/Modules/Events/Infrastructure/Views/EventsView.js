import { EventsFacetsView } from "/js/Modules/Events/Infrastructure/Views/EventsFacetsView.js";
import { EventsFiltersView } from "/js/Modules/Events/Infrastructure/Views/EventsFiltersView.js";
import { EventsHistogramView } from "/js/Modules/Events/Infrastructure/Views/EventsHistogramView.js";
import { EventsTableView } from "/js/Modules/Events/Infrastructure/Views/EventsTableView.js";

/**
 * Transitoria: el visor de eventos ya son cuatro vistas, EventsFiltersView (barra, filtros, pastillas y el estado del
 * hash), EventsHistogramView, EventsFacetsView y EventsTableView; SearchEventsController las usa directamente. Esta
 * solo queda porque el arranque (main.js) aun la nombra: arranca las cuatro. Cuando main.js las arranque, se borra.
 */
export class EventsView {

    static #instance = null;

    #eventsFiltersView;
    #eventsHistogramView;
    #eventsFacetsView;
    #eventsTableView;

    constructor() {
        this.#eventsFiltersView = EventsFiltersView.getInstance();
        this.#eventsHistogramView = EventsHistogramView.getInstance();
        this.#eventsFacetsView = EventsFacetsView.getInstance();
        this.#eventsTableView = EventsTableView.getInstance();
    }

    /**
     * @returns {EventsView}
     */
    static getInstance() {
        EventsView.#instance ??= new EventsView();
        return EventsView.#instance;
    }

    init() {
        this.#eventsFiltersView.init();
        this.#eventsHistogramView.init();
        this.#eventsFacetsView.init();
        this.#eventsTableView.init();
    }
}
