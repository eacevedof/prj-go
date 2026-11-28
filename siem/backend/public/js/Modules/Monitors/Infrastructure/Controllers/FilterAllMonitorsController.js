import { SharedMessageEnum } from "/js/Modules/Shared/Domain/Enums/SharedMessageEnum.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { MonitorsEventEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsEventEnum.js";
import { MonitorsMessageEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsMessageEnum.js";
import { FilterMonitorsDto } from "/js/Modules/Monitors/Application/FilterMonitors/FilterMonitorsDto.js";
import { FilterMonitorsService } from "/js/Modules/Monitors/Application/FilterMonitors/FilterMonitorsService.js";
import { MonitorsListView } from "/js/Modules/Monitors/Infrastructure/Views/MonitorsListView.js";

/**
 * Tabla de la pantalla Monitores (#/monitors): la pinta cada vez que llega la lista (ALL_MONITORS_LISTED, tambien en
 * el auto-refresco) y cada vez que cambia un filtro, con el caso de uso de siempre (FilterMonitors; esta pantalla no
 * filtra por ambito). Guarda los ultimos monitores recibidos para filtrar sin volver a pedirlos.
 */
export class FilterAllMonitorsController {

    #subscriber;
    #monitorsListView;
    #monitors = [];

    constructor() {
        this.#subscriber = Subscriber.getInstance();
        this.#monitorsListView = MonitorsListView.getInstance();
    }

    /**
     * @returns {FilterAllMonitorsController}
     */
    static getInstance() {
        return new FilterAllMonitorsController();
    }

    init() {
        this.#subscriber.subscribe(MonitorsEventEnum.ALL_MONITORS_LISTED, (request) => {
            this.#monitors = Array.isArray(request.monitors) ? request.monitors : [];
            this.invoke({ filters: this.#monitorsListView.getFilters() });
        });
        this.#subscriber.subscribe(MonitorsEventEnum.ALL_MONITORS_FILTERS_CHANGED, (request) => this.invoke(request));
    }

    /**
     * @param {{filters: {monitorText: string, monitorType: string, monitorEnabled: string}}} request
     */
    invoke(request) {
        try {
            const filterMonitorsResultDto = FilterMonitorsService.getInstance().invoke(
                FilterMonitorsDto.fromPrimitives({
                    monitors: this.#monitors,
                    monitorText: request.filters?.monitorText,
                    monitorScope: "",
                    monitorType: request.filters?.monitorType,
                    monitorEnabled: request.filters?.monitorEnabled,
                })
            );
            this.#monitorsListView.renderMonitors(
                filterMonitorsResultDto.getFilteredMonitors(),
                filterMonitorsResultDto.getMonitorsTotal(),
                filterMonitorsResultDto.hasFilters(),
            );
        }
        catch (error) {
            console.error("FilterAllMonitorsController.invoke", error);
            this.#monitorsListView.renderErrors([SharedMessageEnum.UNEXPECTED_ERROR]);
        }
    }
}
