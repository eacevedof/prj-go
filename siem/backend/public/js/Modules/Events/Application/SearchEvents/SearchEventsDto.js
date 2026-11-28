import { EventsPaginationEnum } from "/js/Modules/Events/Domain/Enums/EventsPaginationEnum.js";
import { AbstractEventsFiltersDto } from "/js/Modules/Events/Application/AbstractEventsFiltersDto.js";

/**
 * Entrada del caso de uso: los filtros del visor (AbstractEventsFiltersDto) y la pagina.
 */
export class SearchEventsDto extends AbstractEventsFiltersDto {

    #page;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        super(primitives);
        this.#page = Number(primitives.page) || EventsPaginationEnum.FIRST_PAGE;
    }

    /**
     * @param {Object} primitives
     * @returns {SearchEventsDto}
     */
    static fromPrimitives(primitives = {}) {
        return new SearchEventsDto(primitives);
    }

    /**
     * @returns {number}
     */
    getPage() {
        return this.#page;
    }
}
