/**
 * Resultado del caso de uso: las opciones de los desplegables de proyecto, en orden alfabetico.
 */
export class GetProjectOptionsResultDto {

    #projectOptions;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#projectOptions = (Array.isArray(primitives.projectOptions) ? primitives.projectOptions : [])
            .map((projectOption) => Object.freeze({
                projectUuid: String(projectOption.projectUuid ?? "").trim(),
                projectName: String(projectOption.projectName ?? "").trim(),
            }));
    }

    /**
     * @param {Object} primitives
     * @returns {GetProjectOptionsResultDto}
     */
    static fromPrimitives(primitives = {}) {
        return new GetProjectOptionsResultDto(primitives);
    }

    /**
     * @returns {{projectUuid: string, projectName: string}[]}
     */
    getProjectOptions() {
        return this.#projectOptions;
    }
}
