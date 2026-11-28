import { AbstractEventsFiltersDto } from "/js/Modules/Events/Application/AbstractEventsFiltersDto.js";

/**
 * Entrada del caso de uso: los mismos filtros del visor (AbstractEventsFiltersDto), sin pagina.
 */
export class GetEventsFacetsDto extends AbstractEventsFiltersDto {

    /**
     * @param {Object} primitives
     * @returns {GetEventsFacetsDto}
     */
    static fromPrimitives(primitives = {}) {
        return new GetEventsFacetsDto(primitives);
    }
}
