import { MonitorsKeyEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsKeyEnum.js";
import { MonitorConfigResolver } from "/js/Modules/Monitors/Domain/Services/MonitorConfigResolver.js";
import { MonitorIntervalResolver } from "/js/Modules/Monitors/Domain/Services/MonitorIntervalResolver.js";

/**
 * De lo escrito en el formulario de un monitor al monitor con el contrato de la API (lo que se valida) y al cuerpo
 * del POST / PUT. Lo comparten el alta y el cambio: la API pide el monitor entero en los dos. Funcion pura: sin DOM.
 */
export class MonitorPayloadResolver {

    #monitorConfigResolver;
    #monitorIntervalResolver;

    constructor() {
        this.#monitorConfigResolver = MonitorConfigResolver.getInstance();
        this.#monitorIntervalResolver = MonitorIntervalResolver.getInstance();
    }

    /**
     * @returns {MonitorPayloadResolver}
     */
    static getInstance() {
        return new MonitorPayloadResolver();
    }

    /**
     * Intervalo (lo escrito o el de por defecto de su tipo), umbrales y la config de su tipo.
     * @param {{monitorType: string, monitorName: string, intervalSeconds: string, warningThreshold: string,
     *     criticalThreshold: string, configFields: Object}} writtenMonitor lo escrito en el formulario
     * @returns {{monitorType: string, monitorName: string, intervalSeconds: number, warningThreshold: number|null,
     *     criticalThreshold: number|null, config: Object}}
     */
    getMonitor(writtenMonitor) {
        const monitorType = writtenMonitor.monitorType;
        return {
            monitorType,
            monitorName: writtenMonitor.monitorName,
            intervalSeconds: this.#monitorIntervalResolver.getIntervalSeconds(
                monitorType, this.#monitorConfigResolver.getWrittenIntervalSeconds(writtenMonitor.intervalSeconds)
            ),
            warningThreshold: this.#monitorConfigResolver.getThreshold(monitorType, writtenMonitor.warningThreshold),
            criticalThreshold: this.#monitorConfigResolver.getThreshold(monitorType, writtenMonitor.criticalThreshold),
            config: this.#monitorConfigResolver.getConfig(monitorType, writtenMonitor.configFields),
        };
    }

    /**
     * @param {{monitorType: string, monitorName: string, intervalSeconds: number, warningThreshold: number|null,
     *     criticalThreshold: number|null, config: Object}} monitor el de getMonitor
     * @param {string} agentUuid "" = todos los agentes del proyecto
     * @param {boolean} isEnabled
     * @returns {Object} el cuerpo del POST / PUT de la API (claves snake_case)
     */
    getApiMonitor(monitor, agentUuid, isEnabled) {
        return {
            [MonitorsKeyEnum.MONITOR_TYPE]: monitor.monitorType,
            [MonitorsKeyEnum.MONITOR_NAME]: monitor.monitorName,
            [MonitorsKeyEnum.AGENT_UUID]: agentUuid,
            [MonitorsKeyEnum.IS_ENABLED]: isEnabled,
            [MonitorsKeyEnum.INTERVAL_SECONDS]: monitor.intervalSeconds,
            [MonitorsKeyEnum.CONFIG]: monitor.config,
            [MonitorsKeyEnum.WARNING_THRESHOLD]: monitor.warningThreshold,
            [MonitorsKeyEnum.CRITICAL_THRESHOLD]: monitor.criticalThreshold,
        };
    }
}
