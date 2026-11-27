import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { MonitorsEventEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsEventEnum.js";
import { MonitorsMessageEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsMessageEnum.js";
import { FilterMonitorsDto } from "/js/Modules/Monitors/Application/FilterMonitors/FilterMonitorsDto.js";
import { FilterMonitorsService } from "/js/Modules/Monitors/Application/FilterMonitors/FilterMonitorsService.js";
import { MonitorsView } from "/js/Modules/Monitors/Infrastructure/Views/MonitorsView.js";

/**
 * Tabla de monitores del detalle de un proyecto: la pinta cada vez que llega la lista (MONITORS_LISTED, tambien en el
 * auto-refresco) y cada vez que cambia un filtro. Guarda los ultimos monitores recibidos para filtrar sin volver a
 * pedirlos.
 */
export class FilterMonitorsController {

    #subscriber;
    #monitorsView;
    #monitors = [];

    constructor() {
        this.#subscriber = Subscriber.getInstance();
        this.#monitorsView = MonitorsView.getInstance();
    }

    /**
     * @returns {FilterMonitorsController}
     */
    static getInstance() {
        return new FilterMonitorsController();
    }

    init() {
        this.#subscriber.subscribe(MonitorsEventEnum.MONITORS_LISTED, (request) => {
            this.#monitors = Array.isArray(request.monitors) ? request.monitors : [];
            this.invoke({ filters: this.#monitorsView.getFilters() });
        });
        this.#subscriber.subscribe(MonitorsEventEnum.MONITORS_FILTERS_CHANGED, (request) => this.invoke(request));
    }

    /**
     * @param {{filters: {monitorText: string, monitorScope: string, monitorType: string, monitorEnabled: string}}} request
     */
    invoke(request) {
        try {
            const filterMonitorsResultDto = FilterMonitorsService.getInstance().invoke(
                FilterMonitorsDto.fromPrimitives({
                    monitors: this.#monitors,
                    monitorText: request.filters?.monitorText,
                    monitorScope: request.filters?.monitorScope,
                    monitorType: request.filters?.monitorType,
                    monitorEnabled: request.filters?.monitorEnabled,
                })
            );
            this.#monitorsView.renderFilteredMonitors(filterMonitorsResultDto.getFilteredMonitors());
        }
        catch (error) {
            console.error("FilterMonitorsController.invoke", error);
            this.#monitorsView.renderErrors([MonitorsMessageEnum.UNEXPECTED_ERROR]);
        }
    }
}
