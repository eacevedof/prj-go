import { INTERVAL_MONITOR_TYPES, MonitorDefaultEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorTypeEnum.js";

/**
 * Intervalo de un monitor: el de por defecto de su tipo (MonitorDefaultEnum.INTERVAL_SECONDS_BY_TYPE, si no el comun)
 * y el que se guarda. Los tipos sin intervalo (los de lineas van en cada pasada) y el campo vacio llevan el de por
 * defecto. Lo usan el formulario (valor inicial al cambiar de tipo) y los casos de uso de alta y edicion.
 */
export class MonitorIntervalResolver {

    /**
     * @returns {MonitorIntervalResolver}
     */
    static getInstance() {
        return new MonitorIntervalResolver();
    }

    /**
     * @param {string} monitorType
     * @returns {number}
     */
    getDefaultIntervalSeconds(monitorType) {
        return MonitorDefaultEnum.INTERVAL_SECONDS_BY_TYPE[monitorType] ?? MonitorDefaultEnum.INTERVAL_SECONDS;
    }

    /**
     * @param {string} monitorType
     * @param {number|null} intervalSeconds lo escrito en el formulario (null = vacio; NaN se deja para el validador)
     * @returns {number}
     */
    getIntervalSeconds(monitorType, intervalSeconds) {
        if (!INTERVAL_MONITOR_TYPES.includes(monitorType) || intervalSeconds === null) {
            return this.getDefaultIntervalSeconds(monitorType);
        }
        return intervalSeconds;
    }
}
