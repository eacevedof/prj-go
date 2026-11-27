import { MonitorsKeyEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsKeyEnum.js";
import { MonitorsMessageEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsMessageEnum.js";
import { MonitorConfigResolver } from "/js/Modules/Monitors/Domain/Services/MonitorConfigResolver.js";
import { MonitorIntervalResolver } from "/js/Modules/Monitors/Domain/Services/MonitorIntervalResolver.js";
import { MonitorValidator } from "/js/Modules/Monitors/Domain/Services/MonitorValidator.js";
import { UpdateMonitorResultDto } from "/js/Modules/Monitors/Application/UpdateMonitor/UpdateMonitorResultDto.js";
import { MonitorsWriterHttpRepository } from "/js/Modules/Monitors/Infrastructure/Repositories/MonitorsWriterHttpRepository.js";
import { MonitorsException } from "/js/Modules/Monitors/Domain/Exceptions/MonitorsException.js";

/**
 * Cambia un monitor (nombre, ambito, intervalo, umbrales, config, activo). El PUT lleva el monitor entero.
 */
export class UpdateMonitorService {

    #monitorConfigResolver;
    #monitorIntervalResolver;
    #monitorValidator;
    #monitorsWriterHttpRepository;

    constructor() {
        this.#monitorConfigResolver = MonitorConfigResolver.getInstance();
        this.#monitorIntervalResolver = MonitorIntervalResolver.getInstance();
        this.#monitorValidator = MonitorValidator.getInstance();
        this.#monitorsWriterHttpRepository = MonitorsWriterHttpRepository.getInstance();
    }

    /**
     * @returns {UpdateMonitorService}
     */
    static getInstance() {
        return new UpdateMonitorService();
    }

    /**
     * @param {import("./UpdateMonitorDto.js").UpdateMonitorDto} updateMonitorDto
     * @returns {Promise<UpdateMonitorResultDto>}
     * @throws {MonitorsException}
     */
    async invoke(updateMonitorDto) {
        const monitor = this.#getMonitor(updateMonitorDto);
        const errors = this.#monitorValidator.getErrors(monitor);
        if (!updateMonitorDto.getMonitorUuid()) {
            errors.unshift(MonitorsMessageEnum.MONITOR_UUID_IS_REQUIRED);
        }
        if (errors.length) {
            MonitorsException.badRequestCustom(errors);
        }

        const apiResponse = await this.#monitorsWriterHttpRepository.updateMonitorByMonitorUuid(
            updateMonitorDto.getMonitorUuid(), this.#getApiMonitor(updateMonitorDto, monitor), updateMonitorDto.getDashboardToken()
        );
        if (!apiResponse.status) {
            MonitorsException.fromApiResponse(apiResponse);
        }
        return UpdateMonitorResultDto.fromPrimitives({ monitor: apiResponse.data });
    }

    /**
     * Lo escrito en el formulario con el contrato de la API: intervalo (lo escrito o el de por defecto de su tipo),
     * umbrales y la config de su tipo. Es lo que se valida y lo que se envia.
     * @returns {{monitorType: string, monitorName: string, intervalSeconds: number, warningThreshold: number|null,
     *     criticalThreshold: number|null, config: Object}}
     */
    #getMonitor(updateMonitorDto) {
        const monitorType = updateMonitorDto.getMonitorType();
        return {
            monitorType,
            monitorName: updateMonitorDto.getMonitorName(),
            intervalSeconds: this.#monitorIntervalResolver.getIntervalSeconds(
                monitorType, this.#monitorConfigResolver.getWrittenIntervalSeconds(updateMonitorDto.getIntervalSeconds())
            ),
            warningThreshold: this.#monitorConfigResolver.getThreshold(monitorType, updateMonitorDto.getWarningThreshold()),
            criticalThreshold: this.#monitorConfigResolver.getThreshold(monitorType, updateMonitorDto.getCriticalThreshold()),
            config: this.#monitorConfigResolver.getConfig(monitorType, updateMonitorDto.getConfigFields()),
        };
    }

    /**
     * @returns {Object} el cuerpo del PUT de la API (claves snake_case)
     */
    #getApiMonitor(updateMonitorDto, monitor) {
        return {
            [MonitorsKeyEnum.MONITOR_TYPE]: monitor.monitorType,
            [MonitorsKeyEnum.MONITOR_NAME]: monitor.monitorName,
            [MonitorsKeyEnum.AGENT_UUID]: updateMonitorDto.getAgentUuid(),
            [MonitorsKeyEnum.IS_ENABLED]: updateMonitorDto.isEnabled(),
            [MonitorsKeyEnum.INTERVAL_SECONDS]: monitor.intervalSeconds,
            [MonitorsKeyEnum.CONFIG]: monitor.config,
            [MonitorsKeyEnum.WARNING_THRESHOLD]: monitor.warningThreshold,
            [MonitorsKeyEnum.CRITICAL_THRESHOLD]: monitor.criticalThreshold,
        };
    }
}
