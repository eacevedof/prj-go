export class ListCvesResultDto {

    #checkedAt;
    #nextCheckAt;
    #checkIntervalSeconds;
    #components;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#checkedAt = String(primitives.checkedAt ?? "").trim();
        this.#nextCheckAt = String(primitives.nextCheckAt ?? "").trim();
        this.#checkIntervalSeconds = Number(primitives.checkIntervalSeconds) || 0;
        this.#components = Array.isArray(primitives.components) ? primitives.components : [];
    }

    /**
     * @param {Object} primitives
     * @returns {ListCvesResultDto}
     */
    static fromPrimitives(primitives = {}) {
        return new ListCvesResultDto(primitives);
    }

    /**
     * @returns {string} UTC de la ultima comprobacion ("" = aun ninguna)
     */
    getCheckedAt() {
        return this.#checkedAt;
    }

    /**
     * @returns {string} UTC de la siguiente comprobacion ("" = apagada)
     */
    getNextCheckAt() {
        return this.#nextCheckAt;
    }

    /**
     * @returns {number}
     */
    getCheckIntervalSeconds() {
        return this.#checkIntervalSeconds;
    }

    /**
     * @returns {Object[]} tal cual los da la API (snake_case), ya ordenados de peor a mejor
     */
    getComponents() {
        return this.#components;
    }
}
