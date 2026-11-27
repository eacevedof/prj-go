import { HttpCodeEnum } from "/js/Modules/Shared/Domain/Enums/HttpCodeEnum.js";
import { ApiException } from "/js/Modules/Shared/Domain/Exceptions/ApiException.js";

export class CvesException extends ApiException {

    /**
     * @param {string[]} errors
     * @throws {CvesException}
     */
    static badRequestCustom(errors) {
        throw new CvesException(errors[0], HttpCodeEnum.BAD_REQUEST, errors);
    }

    /**
     * La API respondio con status false: su codigo y su detalle viajan tal cual.
     * @param {{code: number, errors: string[]}} apiResponse
     * @throws {CvesException}
     */
    static fromApiResponse(apiResponse) {
        throw new CvesException(apiResponse.errors[0] ?? "", apiResponse.code, apiResponse.errors);
    }
}
