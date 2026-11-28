import { AbstractMonitorFieldsDto } from "/js/Modules/Monitors/Application/AbstractMonitorFieldsDto.js";

/**
 * Entrada del caso de uso: los campos del formulario (AbstractMonitorFieldsDto) y el proyecto en el que se da de alta.
 */
export class CreateMonitorDto extends AbstractMonitorFieldsDto {

    #projectUuid;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        super(primitives);
        this.#projectUuid = String(primitives.projectUuid ?? "").trim();
    }

    /**
     * @param {Object} primitives
     * @returns {CreateMonitorDto}
     */
    static fromPrimitives(primitives = {}) {
        return new CreateMonitorDto(primitives);
    }

    /**
     * @returns {string}
     */
    getProjectUuid() {
        return this.#projectUuid;
    }
}
