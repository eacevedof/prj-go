import { SearchTextNormalizer } from "/js/Modules/Shared/Domain/Services/SearchTextNormalizer.js";

import { CveSeverityEnum } from "/js/Modules/Cves/Domain/Enums/CveSeverityEnum.js";
import { CvesKeyEnum } from "/js/Modules/Cves/Domain/Enums/CvesKeyEnum.js";

/**
 * Filtros del listado de Vulnerabilidades y su resumen. Se aplican en el front: la API ya trae todo el inventario.
 *   - cveText: busca en proyecto, agente, host, producto, version, nombre, imagen y los ids y resumen de sus CVE.
 *   - cveSeverity: gravedad minima; el componente se queda si tiene alguna CVE igual o peor, y solo con esas.
 *   - isOnlyWithCves / isOnlyExposed: solo los que tienen alguna CVE / solo lo que se ve desde fuera.
 */
export class CvesFilterer {

    #searchTextNormalizer;

    constructor() {
        this.#searchTextNormalizer = SearchTextNormalizer.getInstance();
    }

    /**
     * @returns {CvesFilterer}
     */
    static getInstance() {
        return new CvesFilterer();
    }

    /**
     * @param {Object[]} components tal cual los da la API
     * @param {{cveText: string, cveSeverity: string, isOnlyWithCves: boolean, isOnlyExposed: boolean}} filters
     * @returns {Object[]} copias (con las cves filtradas por gravedad); el orden de la API se mantiene
     */
    getFiltered(components, filters) {
        const cveText = this.#searchTextNormalizer.getNormalized(filters.cveText ?? "");
        const minimumRank = CveSeverityEnum.RANKS[filters.cveSeverity] ?? CveSeverityEnum.NO_MINIMUM_RANK;
        return components
            .map((component) => ({
                ...component,
                [CvesKeyEnum.CVES]: this.#getCves(component).filter((cve) => this.#getRank(cve) >= minimumRank),
            }))
            .filter((component) => {
                const hasCves = component[CvesKeyEnum.CVES].length > 0;
                if ((filters.isOnlyWithCves || minimumRank > CveSeverityEnum.NO_MINIMUM_RANK) && !hasCves) return false;
                if (filters.isOnlyExposed && component[CvesKeyEnum.IS_EXPOSED] !== true) return false;
                return !cveText || this.#getSearchableText(component).includes(cveText);
            });
    }

    /**
     * @param {{cveText: string, cveSeverity: string, isOnlyWithCves: boolean, isOnlyExposed: boolean}} filters
     * @returns {boolean}
     */
    hasFilters(filters) {
        return Boolean(String(filters.cveText ?? "").trim() || filters.cveSeverity || filters.isOnlyWithCves || filters.isOnlyExposed);
    }

    /**
     * Resumen de la cabecera, sobre todo el inventario (sin filtros). Las CVE se cuentan una vez aunque afecten a
     * varios agentes.
     * @param {Object[]} components
     * @returns {{components: number, withCves: number, criticalCves: number, kevCves: number}}
     */
    getSummary(components) {
        const criticalCveIds = new Set();
        const kevCveIds = new Set();
        let withCves = 0;
        components.forEach((component) => {
            const cves = this.#getCves(component);
            if (cves.length > 0) withCves++;
            cves.forEach((cve) => {
                if (cve[CvesKeyEnum.SEVERITY] === CveSeverityEnum.CRITICAL) criticalCveIds.add(cve[CvesKeyEnum.CVE_ID]);
                if (cve[CvesKeyEnum.IS_KEV] === true) kevCveIds.add(cve[CvesKeyEnum.CVE_ID]);
            });
        });
        return { components: components.length, withCves, criticalCves: criticalCveIds.size, kevCves: kevCveIds.size };
    }

    #getCves(component) {
        return Array.isArray(component[CvesKeyEnum.CVES]) ? component[CvesKeyEnum.CVES] : [];
    }

    #getRank(cve) {
        return CveSeverityEnum.RANKS[cve[CvesKeyEnum.SEVERITY]] ?? 0;
    }

    #getSearchableText(component) {
        const cvesText = this.#getCves(component)
            .flatMap((cve) => [cve[CvesKeyEnum.CVE_ID], cve[CvesKeyEnum.OSV_ID], cve[CvesKeyEnum.SUMMARY]]);
        return this.#searchTextNormalizer.getNormalized([
            component[CvesKeyEnum.PROJECT_NAME],
            component[CvesKeyEnum.AGENT_NAME],
            component[CvesKeyEnum.HOST_NAME],
            component[CvesKeyEnum.PRODUCT],
            component[CvesKeyEnum.VERSION],
            component[CvesKeyEnum.NAME],
            component[CvesKeyEnum.IMAGE],
            ...cvesText,
        ].map((value) => String(value ?? "")).join(" "));
    }
}
