import { CvesKeyEnum } from "/js/Modules/Cves/Domain/Enums/CvesKeyEnum.js";
import { ListCvesResultDto } from "/js/Modules/Cves/Application/ListCves/ListCvesResultDto.js";
import { CvesReaderHttpRepository } from "/js/Modules/Cves/Infrastructure/Repositories/CvesReaderHttpRepository.js";
import { CvesException } from "/js/Modules/Cves/Domain/Exceptions/CvesException.js";

/**
 * El inventario de infra de todos los agentes con las CVE de cada pieza, para la pantalla Vulnerabilidades (#/cves).
 */
export class ListCvesService {

    #cvesReaderHttpRepository;

    constructor() {
        this.#cvesReaderHttpRepository = CvesReaderHttpRepository.getInstance();
    }

    /**
     * @returns {ListCvesService}
     */
    static getInstance() {
        return new ListCvesService();
    }

    /**
     * @param {import("./ListCvesDto.js").ListCvesDto} listCvesDto
     * @returns {Promise<ListCvesResultDto>}
     * @throws {CvesException}
     */
    async invoke(listCvesDto) {
        const apiResponse = await this.#cvesReaderHttpRepository.getCves(listCvesDto.getDashboardToken());
        if (!apiResponse.status) {
            CvesException.fromApiResponse(apiResponse);
        }
        return ListCvesResultDto.fromPrimitives({
            checkedAt: apiResponse.data?.[CvesKeyEnum.CHECKED_AT],
            nextCheckAt: apiResponse.data?.[CvesKeyEnum.NEXT_CHECK_AT],
            checkIntervalSeconds: apiResponse.data?.[CvesKeyEnum.CHECK_INTERVAL_SECONDS],
            components: apiResponse.data?.[CvesKeyEnum.COMPONENTS],
        });
    }
}
