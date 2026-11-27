import { MonitorsFilterer } from "/js/Modules/Monitors/Domain/Services/MonitorsFilterer.js";
import { FilterMonitorsResultDto } from "/js/Modules/Monitors/Application/FilterMonitors/FilterMonitorsResultDto.js";

/**
 * Filtra la tabla de monitores del detalle de un proyecto. Sin API: ListMonitors ya los trae todos.
 */
export class FilterMonitorsService {

    #monitorsFilterer;

    constructor() {
        this.#monitorsFilterer = MonitorsFilterer.getInstance();
    }

    /**
     * @returns {FilterMonitorsService}
     */
    static getInstance() {
        return new FilterMonitorsService();
    }

    /**
     * @param {import("./FilterMonitorsDto.js").FilterMonitorsDto} filterMonitorsDto
     * @returns {FilterMonitorsResultDto}
     */
    invoke(filterMonitorsDto) {
        const filters = {
            monitorText: filterMonitorsDto.getMonitorText(),
            monitorScope: filterMonitorsDto.getMonitorScope(),
            monitorType: filterMonitorsDto.getMonitorType(),
            monitorEnabled: filterMonitorsDto.getMonitorEnabled(),
        };
        return FilterMonitorsResultDto.fromPrimitives({
            filteredMonitors: this.#monitorsFilterer.getFiltered(filterMonitorsDto.getMonitors(), filters),
            monitorsTotal: filterMonitorsDto.getMonitors().length,
            hasFilters: this.#monitorsFilterer.hasFilters(filters),
        });
    }
}
