import { LocaleEnum } from "/js/Modules/Shared/Domain/Enums/LocaleEnum.js";

import { ProjectsKeyEnum } from "/js/Modules/Projects/Domain/Enums/ProjectsKeyEnum.js";

/**
 * Las opciones de los desplegables de proyecto (selector del menu, altas de agente y de monitor, Descargas): uuid y
 * nombre de cada proyecto, en orden alfabetico. Nunca se elige uno por defecto: eso lo decide quien lo usa.
 */
export class ProjectOptionsSorter {

    /**
     * @returns {ProjectOptionsSorter}
     */
    static getInstance() {
        return new ProjectOptionsSorter();
    }

    /**
     * @param {Object[]} projects tal cual los da la API (project_uuid, project_name)
     * @returns {{projectUuid: string, projectName: string}[]} A->Z por nombre
     */
    getSortedOptions(projects) {
        return projects
            .map((project) => ({
                projectUuid: String(project[ProjectsKeyEnum.PROJECT_UUID] ?? "").trim(),
                projectName: String(project[ProjectsKeyEnum.PROJECT_NAME] ?? "").trim(),
            }))
            .sort((first, second) => first.projectName.localeCompare(second.projectName, LocaleEnum.SORT, { sensitivity: "base" }));
    }
}
