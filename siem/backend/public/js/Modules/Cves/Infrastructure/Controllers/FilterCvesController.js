import { SharedMessageEnum } from "/js/Modules/Shared/Domain/Enums/SharedMessageEnum.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { CvesEventEnum } from "/js/Modules/Cves/Domain/Enums/CvesEventEnum.js";
import { CvesMessageEnum } from "/js/Modules/Cves/Domain/Enums/CvesMessageEnum.js";
import { FilterCvesDto } from "/js/Modules/Cves/Application/FilterCves/FilterCvesDto.js";
import { FilterCvesService } from "/js/Modules/Cves/Application/FilterCves/FilterCvesService.js";
import { CvesView } from "/js/Modules/Cves/Infrastructure/Views/CvesView.js";

/**
 * Tabla de la pantalla Vulnerabilidades (#/cves): la pinta cada vez que llega el inventario (CVES_LISTED, tambien en
 * el auto-refresco) y cada vez que cambia un filtro (FilterCves, en el front). Guarda lo ultimo recibido para filtrar
 * sin volver a pedirlo.
 */
export class FilterCvesController {

    #subscriber;
    #cvesView;
    #components = [];

    constructor() {
        this.#subscriber = Subscriber.getInstance();
        this.#cvesView = CvesView.getInstance();
    }

    /**
     * @returns {FilterCvesController}
     */
    static getInstance() {
        return new FilterCvesController();
    }

    init() {
        this.#subscriber.subscribe(CvesEventEnum.CVES_LISTED, (request) => {
            this.#components = Array.isArray(request.components) ? request.components : [];
            this.invoke({ filters: this.#cvesView.getFilters() });
        });
        this.#subscriber.subscribe(CvesEventEnum.CVES_FILTERS_CHANGED, (request) => this.invoke(request));
    }

    /**
     * @param {{filters: {cveText: string, cveSeverity: string, isOnlyWithCves: boolean, isOnlyExposed: boolean}}} request
     */
    invoke(request) {
        try {
            const filterCvesResultDto = FilterCvesService.getInstance().invoke(
                FilterCvesDto.fromPrimitives({ components: this.#components, ...(request.filters ?? {}) })
            );
            this.#cvesView.renderComponents(
                filterCvesResultDto.getFilteredComponents(),
                filterCvesResultDto.getComponentsTotal(),
                filterCvesResultDto.hasFilters(),
                filterCvesResultDto.getSummary(),
            );
        }
        catch (error) {
            console.error("FilterCvesController.invoke", error);
            this.#cvesView.renderErrors([SharedMessageEnum.UNEXPECTED_ERROR]);
        }
    }
}
