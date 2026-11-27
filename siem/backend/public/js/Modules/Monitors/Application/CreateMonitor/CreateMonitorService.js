import { MonitorsKeyEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsKeyEnum.js";
import { MonitorsMessageEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsMessageEnum.js";
import { MonitorConfigResolver } from "/js/Modules/Monitors/Domain/Services/MonitorConfigResolver.js";
import { MonitorIntervalResolver } from "/js/Modules/Monitors/Domain/Services/MonitorIntervalResolver.js";
import { MonitorValidator } from "/js/Modules/Monitors/Domain/Services/MonitorValidator.js";
import { CreateMonitorResultDto } from "/js/Modules/Monitors/Application/CreateMonitor/CreateMonitorResultDto.js";
import { MonitorsWriterHttpRepository } from "/js/Modules/Monitors/Infrastructure/Repositories/MonitorsWriterHttpRepository.js";
import { MonitorsException } from "/js/Modules/Monitors/Domain/Exceptions/MonitorsException.js";

/**
 * Alta de un monitor (recurso a vigilar) en un proyecto. Los agentes del proyecto lo descargan solos en su siguiente
 * sincronizacion: no hay que tocar nada en los servidores.
 */
export class CreateMonitorService {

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
     * @returns {CreateMonitorService}
     */
    static getInstance() {
        return new CreateMonitorService();
    }

    /**
     * @param {import("./CreateMonitorDto.js").CreateMonitorDto} createMonitorDto
     * @returns {Promise<CreateMonitorResultDto>}
     * @throws {MonitorsException}
     */
    async invoke(createMonitorDto) {
        const monitor = this.#getMonitor(createMonitorDto);
        const errors = this.#monitorValidator.getErrors(monitor);
        if (!createMonitorDto.getProjectUuid()) {
            errors.unshift(MonitorsMessageEnum.PROJECT_UUID_IS_REQUIRED);
        }
        if (errors.length) {
            MonitorsException.badRequestCustom(errors);
        }

        const apiResponse = await this.#monitorsWriterHttpRepository.createMonitorInProject(
            createMonitorDto.getProjectUuid(), this.#getApiMonitor(createMonitorDto, monitor), createMonitorDto.getDashboardToken()
        );
        if (!apiResponse.status) {
            MonitorsException.fromApiResponse(apiResponse);
        }
        return CreateMonitorResultDto.fromPrimitives({ monitor: apiResponse.data });
    }

    /**
     * Lo escrito en el formulario con el contrato de la API: intervalo (lo escrito o el de por defecto de su tipo),
     * umbrales y la config de su tipo. Es lo que se valida y lo que se envia.
     * @returns {{monitorType: string, monitorName: string, intervalSeconds: number, warningThreshold: number|null,
     *     criticalThreshold: number|null, config: Object}}
     */
    #getMonitor(createMonitorDto) {
        const monitorType = createMonitorDto.getMonitorType();
        return {
            monitorType,
            monitorName: createMonitorDto.getMonitorName(),
            intervalSeconds: this.#monitorIntervalResolver.getIntervalSeconds(
                monitorType, this.#monitorConfigResolver.getWrittenIntervalSeconds(createMonitorDto.getIntervalSeconds())
            ),
            warningThreshold: this.#monitorConfigResolver.getThreshold(monitorType, createMonitorDto.getWarningThreshold()),
            criticalThreshold: this.#monitorConfigResolver.getThreshold(monitorType, createMonitorDto.getCriticalThreshold()),
            config: this.#monitorConfigResolver.getConfig(monitorType, createMonitorDto.getConfigFields()),
        };
    }

    /**
     * @returns {Object} el cuerpo del POST de la API (claves snake_case)
     */
    #getApiMonitor(createMonitorDto, monitor) {
        return {
            [MonitorsKeyEnum.MONITOR_TYPE]: monitor.monitorType,
            [MonitorsKeyEnum.MONITOR_NAME]: monitor.monitorName,
            [MonitorsKeyEnum.AGENT_UUID]: createMonitorDto.getAgentUuid(),
            [MonitorsKeyEnum.IS_ENABLED]: createMonitorDto.isEnabled(),
            [MonitorsKeyEnum.INTERVAL_SECONDS]: monitor.intervalSeconds,
            [MonitorsKeyEnum.CONFIG]: monitor.config,
            [MonitorsKeyEnum.WARNING_THRESHOLD]: monitor.warningThreshold,
            [MonitorsKeyEnum.CRITICAL_THRESHOLD]: monitor.criticalThreshold,
        };
    }
}
