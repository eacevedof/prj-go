import { AbstractEventsFiltersDto } from "/js/Modules/Events/Application/AbstractEventsFiltersDto.js";

/**
 * Entrada del caso de uso: los mismos filtros del visor (AbstractEventsFiltersDto), sin pagina.
 */
export class GetEventsHistogramDto extends AbstractEventsFiltersDto {

    /**
     * @param {Object} primitives
     * @returns {GetEventsHistogramDto}
     */
    static fromPrimitives(primitives = {}) {
        return new GetEventsHistogramDto(primitives);
    }
}
