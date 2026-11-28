import { MonitorsMessageEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsMessageEnum.js";
import { MonitorPayloadResolver } from "/js/Modules/Monitors/Domain/Services/MonitorPayloadResolver.js";
import { MonitorValidator } from "/js/Modules/Monitors/Domain/Services/MonitorValidator.js";
import { CreateMonitorResultDto } from "/js/Modules/Monitors/Application/CreateMonitor/CreateMonitorResultDto.js";
import { MonitorsWriterHttpRepository } from "/js/Modules/Monitors/Infrastructure/Repositories/MonitorsWriterHttpRepository.js";
import { MonitorsException } from "/js/Modules/Monitors/Domain/Exceptions/MonitorsException.js";

/**
 * Alta de un monitor (recurso a vigilar) en un proyecto. Los agentes del proyecto lo descargan solos en su siguiente
 * sincronizacion: no hay que tocar nada en los servidores.
 */
export class CreateMonitorService {

    #monitorPayloadResolver;
    #monitorValidator;
    #monitorsWriterHttpRepository;

    constructor() {
        this.#monitorPayloadResolver = MonitorPayloadResolver.getInstance();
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
        const monitor = this.#monitorPayloadResolver.getMonitor(createMonitorDto.getWrittenMonitor());
        const errors = this.#monitorValidator.getErrors(monitor);
        if (!createMonitorDto.getProjectUuid()) {
            errors.unshift(MonitorsMessageEnum.PROJECT_UUID_IS_REQUIRED);
        }
        if (errors.length) {
            MonitorsException.badRequestCustom(errors);
        }

        const apiResponse = await this.#monitorsWriterHttpRepository.createMonitorInProject(
            createMonitorDto.getProjectUuid(),
            this.#monitorPayloadResolver.getApiMonitor(monitor, createMonitorDto.getAgentUuid(), createMonitorDto.isEnabled()),
            createMonitorDto.getDashboardToken()
        );
        if (!apiResponse.status) {
            MonitorsException.fromApiResponse(apiResponse);
        }
        return CreateMonitorResultDto.fromPrimitives({ monitor: apiResponse.data });
    }
}
