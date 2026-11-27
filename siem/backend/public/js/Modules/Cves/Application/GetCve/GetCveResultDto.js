export class GetCveResultDto {

    #cve;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#cve = primitives.cve && typeof primitives.cve === "object" ? primitives.cve : {};
    }

    /**
     * @param {Object} primitives
     * @returns {GetCveResultDto}
     */
    static fromPrimitives(primitives = {}) {
        return new GetCveResultDto(primitives);
    }

    /**
     * @returns {Object} la ficha tal cual la da la API (snake_case), con las piezas del inventario que afecta
     */
    getCve() {
        return this.#cve;
    }
}
