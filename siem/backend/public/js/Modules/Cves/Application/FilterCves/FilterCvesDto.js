export class FilterCvesDto {

    #components;
    #cveText;
    #cveSeverity;
    #isOnlyWithCves;
    #isOnlyExposed;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#components = Array.isArray(primitives.components) ? primitives.components : [];
        this.#cveText = String(primitives.cveText ?? "").trim();
        this.#cveSeverity = String(primitives.cveSeverity ?? "").trim();
        this.#isOnlyWithCves = primitives.isOnlyWithCves === true;
        this.#isOnlyExposed = primitives.isOnlyExposed === true;
    }

    /**
     * @param {Object} primitives
     * @returns {FilterCvesDto}
     */
    static fromPrimitives(primitives = {}) {
        return new FilterCvesDto(primitives);
    }

    /**
     * @returns {Object[]}
     */
    getComponents() {
        return this.#components;
    }

    /**
     * @returns {{cveText: string, cveSeverity: string, isOnlyWithCves: boolean, isOnlyExposed: boolean}}
     */
    getFilters() {
        return {
            cveText: this.#cveText,
            cveSeverity: this.#cveSeverity,
            isOnlyWithCves: this.#isOnlyWithCves,
            isOnlyExposed: this.#isOnlyExposed,
        };
    }
}
