import { SearchTextNormalizer } from "/js/Modules/Shared/Domain/Services/SearchTextNormalizer.js";

import { MonitorsFilterEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsFilterEnum.js";
import { MonitorsKeyEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsKeyEnum.js";

/**
 * Filtros de la tabla de monitores de un proyecto. Se aplican en el front: los monitores de un proyecto son pocos y la
 * lista ya llega entera.
 */
export class MonitorsFilterer {

    #searchTextNormalizer;

    constructor() {
        this.#searchTextNormalizer = SearchTextNormalizer.getInstance();
    }

    /**
     * @returns {MonitorsFilterer}
     */
    static getInstance() {
        return new MonitorsFilterer();
    }

    /**
     * @param {Object[]} monitors tal cual los da la API
     * @param {{monitorText: string, monitorScope: string, monitorType: string, monitorEnabled: string}} filters vacio =
     *     sin ese filtro
     * @returns {Object[]}
     */
    getFiltered(monitors, filters) {
        const monitorText = this.#searchTextNormalizer.getNormalized(filters.monitorText);
        const monitorScope = String(filters.monitorScope ?? "");
        const monitorType = String(filters.monitorType ?? "");
        const monitorEnabled = String(filters.monitorEnabled ?? "");
        return monitors.filter((monitor) => {
            if (!this.#isInScope(monitor, monitorScope)) return false;
            if (monitorType && monitor[MonitorsKeyEnum.MONITOR_TYPE] !== monitorType) return false;
            if (monitorEnabled && this.#getEnabledValue(monitor) !== monitorEnabled) return false;
            if (!monitorText) return true;
            return this.#getSearchableText(monitor).includes(monitorText);
        });
    }

    /**
     * @param {{monitorText: string, monitorScope: string, monitorType: string, monitorEnabled: string}} filters
     * @returns {boolean}
     */
    hasFilters(filters) {
        return Boolean(String(filters.monitorText ?? "").trim() || filters.monitorScope || filters.monitorType || filters.monitorEnabled);
    }

    /**
     * Sin ambito, todos; SCOPE_ALL_AGENTS, los de todos los agentes (sin agent_uuid); un agent_uuid, los de ese agente.
     */
    #isInScope(monitor, monitorScope) {
        const agentUuid = String(monitor[MonitorsKeyEnum.AGENT_UUID] ?? "");
        if (!monitorScope) return true;
        if (monitorScope === MonitorsFilterEnum.SCOPE_ALL_AGENTS) return agentUuid === "";
        return agentUuid === monitorScope;
    }

    #getEnabledValue(monitor) {
        return monitor[MonitorsKeyEnum.IS_ENABLED] ? MonitorsFilterEnum.ENABLED_YES : MonitorsFilterEnum.ENABLED_NO;
    }

    /**
     * El texto busca en uuid, nombre, tipo, agente y los valores de su configuracion (ruta, patron, interfaz, listas),
     * sin tildes ni mayusculas.
     */
    #getSearchableText(monitor) {
        const configValues = Object.values(monitor[MonitorsKeyEnum.CONFIG] ?? {})
            .flatMap((value) => (Array.isArray(value) ? value : [value]))
            .filter((value) => typeof value === "string" || typeof value === "number");
        return this.#searchTextNormalizer.getNormalized([
            monitor[MonitorsKeyEnum.MONITOR_UUID],
            monitor[MonitorsKeyEnum.MONITOR_NAME],
            monitor[MonitorsKeyEnum.MONITOR_TYPE],
            monitor[MonitorsKeyEnum.AGENT_NAME],
            monitor[MonitorsKeyEnum.PROJECT_NAME],
            ...configValues,
        ].map((value) => String(value ?? "")).join(" "));
    }
}
