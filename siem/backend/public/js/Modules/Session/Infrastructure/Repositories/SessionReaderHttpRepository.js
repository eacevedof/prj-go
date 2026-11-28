import { ApiPathEnum } from "/js/Modules/Shared/Domain/Enums/ApiPathEnum.js";
import { HttpRequester } from "/js/Modules/Shared/Infrastructure/Components/HttpRequester.js";

export class SessionReaderHttpRepository {

    #httpRequester;

    constructor() {
        this.#httpRequester = HttpRequester.getInstance();
    }

    /**
     * @returns {SessionReaderHttpRepository}
     */
    static getInstance() {
        return new SessionReaderHttpRepository();
    }

    /**
     * GET /api/v1/dashboard con el token: status true = el token vale; 401 = no. La API no tiene endpoint de login:
     * la lectura autenticada mas ligera hace de comprobacion del token.
     * @param {string} dashboardToken
     */
    async getDashboardTokenCheck(dashboardToken) {
        return this.#httpRequester.getResult(ApiPathEnum.DASHBOARD, {}, dashboardToken);
    }
}
