import { MonitorsKeyEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsKeyEnum.js";
import { ListAllMonitorsResultDto } from "/js/Modules/Monitors/Application/ListAllMonitors/ListAllMonitorsResultDto.js";
import { MonitorsReaderHttpRepository } from "/js/Modules/Monitors/Infrastructure/Repositories/MonitorsReaderHttpRepository.js";
import { MonitorsException } from "/js/Modules/Monitors/Domain/Exceptions/MonitorsException.js";

/**
 * Todos los monitores de todos los proyectos, para la pantalla Monitores (#/monitors).
 */
export class ListAllMonitorsService {

    #monitorsReaderHttpRepository;

    constructor() {
        this.#monitorsReaderHttpRepository = MonitorsReaderHttpRepository.getInstance();
    }

    /**
     * @returns {ListAllMonitorsService}
     */
    static getInstance() {
        return new ListAllMonitorsService();
    }

    /**
     * @param {import("./ListAllMonitorsDto.js").ListAllMonitorsDto} listAllMonitorsDto
     * @returns {Promise<ListAllMonitorsResultDto>}
     * @throws {MonitorsException}
     */
    async invoke(listAllMonitorsDto) {
        const apiResponse = await this.#monitorsReaderHttpRepository.getAllMonitors(listAllMonitorsDto.getDashboardToken());
        if (!apiResponse.status) {
            MonitorsException.fromApiResponse(apiResponse);
        }
        return ListAllMonitorsResultDto.fromPrimitives({ monitors: apiResponse.data?.[MonitorsKeyEnum.MONITORS] });
    }
}
