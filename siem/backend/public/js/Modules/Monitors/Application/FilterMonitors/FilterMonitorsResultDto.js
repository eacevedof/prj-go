/**
 * Resultado del caso de uso: los monitores que cumplen los filtros y cuantos hay en total.
 */
export class FilterMonitorsResultDto {

    #filteredMonitors;
    #monitorsTotal;
    #hasFilters;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#filteredMonitors = Array.isArray(primitives.filteredMonitors) ? primitives.filteredMonitors : [];
        this.#monitorsTotal = Number(primitives.monitorsTotal) || 0;
        this.#hasFilters = primitives.hasFilters === true;
    }

    /**
     * @param {Object} primitives
     * @returns {FilterMonitorsResultDto}
     */
    static fromPrimitives(primitives = {}) {
        return new FilterMonitorsResultDto(primitives);
    }

    /**
     * @returns {Object[]}
     */
    getFilteredMonitors() {
        return this.#filteredMonitors;
    }

    /**
     * @returns {number}
     */
    getMonitorsTotal() {
        return this.#monitorsTotal;
    }

    /**
     * @returns {boolean}
     */
    hasFilters() {
        return this.#hasFilters;
    }
}
