export class FilterCvesResultDto {

    #filteredComponents;
    #componentsTotal;
    #hasFilters;
    #summary;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#filteredComponents = Array.isArray(primitives.filteredComponents) ? primitives.filteredComponents : [];
        this.#componentsTotal = Number(primitives.componentsTotal) || 0;
        this.#hasFilters = primitives.hasFilters === true;
        this.#summary = primitives.summary ?? { components: 0, withCves: 0, criticalCves: 0, kevCves: 0 };
    }

    /**
     * @param {Object} primitives
     * @returns {FilterCvesResultDto}
     */
    static fromPrimitives(primitives = {}) {
        return new FilterCvesResultDto(primitives);
    }

    /**
     * @returns {Object[]}
     */
    getFilteredComponents() {
        return this.#filteredComponents;
    }

    /**
     * @returns {number}
     */
    getComponentsTotal() {
        return this.#componentsTotal;
    }

    /**
     * @returns {boolean}
     */
    hasFilters() {
        return this.#hasFilters;
    }

    /**
     * @returns {{components: number, withCves: number, criticalCves: number, kevCves: number}} de todo el inventario
     */
    getSummary() {
        return this.#summary;
    }
}
