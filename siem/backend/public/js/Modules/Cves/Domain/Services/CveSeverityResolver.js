import { CveSeverityEnum } from "/js/Modules/Cves/Domain/Enums/CveSeverityEnum.js";
import { CvesKeyEnum } from "/js/Modules/Cves/Domain/Enums/CvesKeyEnum.js";

/**
 * Gravedad de una CVE tal cual llega de la API, ya validada: lo que no es una gravedad conocida (vacio, null, un valor
 * nuevo del backend) se trata como UNKNOWN ("sin puntuar"). Lo usan el listado y la ficha.
 */
export class CveSeverityResolver {

    /**
     * @returns {CveSeverityResolver}
     */
    static getInstance() {
        return new CveSeverityResolver();
    }

    /**
     * @param {Object} cve tal cual la da la API (snake_case)
     * @returns {string} uno de CveSeverityEnum.VALUES
     */
    getSeverity(cve) {
        const severity = cve?.[CvesKeyEnum.SEVERITY];
        return CveSeverityEnum.VALUES.includes(severity) ? severity : CveSeverityEnum.UNKNOWN;
    }
}
