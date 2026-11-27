import { ProjectOptionsSorter } from "/js/Modules/Projects/Domain/Services/ProjectOptionsSorter.js";
import { GetProjectOptionsResultDto } from "/js/Modules/Projects/Application/GetProjectOptions/GetProjectOptionsResultDto.js";

/**
 * Las opciones de los desplegables de proyecto (menu, altas de agente y de monitor, Descargas) en orden A->Z. Sin API:
 * quien lo llama ya tiene los proyectos del dashboard.
 */
export class GetProjectOptionsService {

    #projectOptionsSorter;

    constructor() {
        this.#projectOptionsSorter = ProjectOptionsSorter.getInstance();
    }

    /**
     * @returns {GetProjectOptionsService}
     */
    static getInstance() {
        return new GetProjectOptionsService();
    }

    /**
     * @param {import("./GetProjectOptionsDto.js").GetProjectOptionsDto} getProjectOptionsDto
     * @returns {GetProjectOptionsResultDto}
     */
    invoke(getProjectOptionsDto) {
        return GetProjectOptionsResultDto.fromPrimitives({
            projectOptions: this.#projectOptionsSorter.getSortedOptions(getProjectOptionsDto.getProjects()),
        });
    }
}
