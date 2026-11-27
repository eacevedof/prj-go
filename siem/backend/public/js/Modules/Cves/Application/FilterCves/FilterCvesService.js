import { CvesFilterer } from "/js/Modules/Cves/Domain/Services/CvesFilterer.js";
import { FilterCvesResultDto } from "/js/Modules/Cves/Application/FilterCves/FilterCvesResultDto.js";

/**
 * Filtra en el front el inventario con sus CVE (la API ya lo trae entero) y calcula el resumen de la cabecera.
 */
export class FilterCvesService {

    #cvesFilterer;

    constructor() {
        this.#cvesFilterer = CvesFilterer.getInstance();
    }

    /**
     * @returns {FilterCvesService}
     */
    static getInstance() {
        return new FilterCvesService();
    }

    /**
     * @param {import("./FilterCvesDto.js").FilterCvesDto} filterCvesDto
     * @returns {FilterCvesResultDto}
     */
    invoke(filterCvesDto) {
        const filters = filterCvesDto.getFilters();
        return FilterCvesResultDto.fromPrimitives({
            filteredComponents: this.#cvesFilterer.getFiltered(filterCvesDto.getComponents(), filters),
            componentsTotal: filterCvesDto.getComponents().length,
            hasFilters: this.#cvesFilterer.hasFilters(filters),
            summary: this.#cvesFilterer.getSummary(filterCvesDto.getComponents()),
        });
    }
}
