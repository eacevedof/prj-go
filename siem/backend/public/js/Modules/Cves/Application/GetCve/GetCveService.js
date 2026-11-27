import { CvesMessageEnum } from "/js/Modules/Cves/Domain/Enums/CvesMessageEnum.js";
import { GetCveResultDto } from "/js/Modules/Cves/Application/GetCve/GetCveResultDto.js";
import { CvesReaderHttpRepository } from "/js/Modules/Cves/Infrastructure/Repositories/CvesReaderHttpRepository.js";
import { CvesException } from "/js/Modules/Cves/Domain/Exceptions/CvesException.js";

/**
 * La ficha de una CVE (#/cves/<cve_id>).
 */
export class GetCveService {

    #cvesReaderHttpRepository;

    constructor() {
        this.#cvesReaderHttpRepository = CvesReaderHttpRepository.getInstance();
    }

    /**
     * @returns {GetCveService}
     */
    static getInstance() {
        return new GetCveService();
    }

    /**
     * @param {import("./GetCveDto.js").GetCveDto} getCveDto
     * @returns {Promise<GetCveResultDto>}
     * @throws {CvesException}
     */
    async invoke(getCveDto) {
        if (!getCveDto.getCveId()) {
            CvesException.badRequestCustom([CvesMessageEnum.CVE_ID_IS_REQUIRED]);
        }
        const apiResponse = await this.#cvesReaderHttpRepository.getCveByCveId(getCveDto.getCveId(), getCveDto.getDashboardToken());
        if (!apiResponse.status) {
            CvesException.fromApiResponse(apiResponse);
        }
        return GetCveResultDto.fromPrimitives({ cve: apiResponse.data });
    }
}
