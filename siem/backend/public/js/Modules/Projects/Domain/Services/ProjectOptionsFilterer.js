import { SearchTextNormalizer } from "/js/Modules/Shared/Domain/Services/SearchTextNormalizer.js";

/**
 * El buscador de los desplegables de proyecto (selector del menu): las opciones cuyo nombre contiene lo escrito, sin
 * tildes ni mayusculas ("produccion" encuentra "Producción"), en el mismo orden en que llegan.
 */
export class ProjectOptionsFilterer {

    #searchTextNormalizer;

    constructor() {
        this.#searchTextNormalizer = SearchTextNormalizer.getInstance();
    }

    /**
     * @returns {ProjectOptionsFilterer}
     */
    static getInstance() {
        return new ProjectOptionsFilterer();
    }

    /**
     * @param {{projectUuid: string, projectName: string}[]} projectOptions las de ProjectOptionsSorter
     * @param {string} searchText lo escrito en el buscador ("" = todas)
     * @returns {{projectUuid: string, projectName: string}[]}
     */
    getFiltered(projectOptions, searchText) {
        const normalizedSearchText = this.#searchTextNormalizer.getNormalized(searchText);
        return projectOptions.filter((option) => this.#searchTextNormalizer.getNormalized(option.projectName).includes(normalizedSearchText));
    }
}
