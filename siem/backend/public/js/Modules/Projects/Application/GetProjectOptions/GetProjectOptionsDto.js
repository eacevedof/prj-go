/**
 * Entrada del caso de uso: los proyectos tal cual los da la API (GET /api/v1/dashboard).
 */
export class GetProjectOptionsDto {

    #projects;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#projects = Array.isArray(primitives.projects) ? primitives.projects : [];
    }

    /**
     * @param {Object} primitives
     * @returns {GetProjectOptionsDto}
     */
    static fromPrimitives(primitives = {}) {
        return new GetProjectOptionsDto(primitives);
    }

    /**
     * @returns {Object[]}
     */
    getProjects() {
        return this.#projects;
    }
}
