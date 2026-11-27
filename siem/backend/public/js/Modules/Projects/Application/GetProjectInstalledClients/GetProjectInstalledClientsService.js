import { ProjectsKeyEnum } from "/js/Modules/Projects/Domain/Enums/ProjectsKeyEnum.js";
import { ProjectsMessageEnum } from "/js/Modules/Projects/Domain/Enums/ProjectsMessageEnum.js";
import { ClientUninstallCommandBuilder } from "/js/Modules/Projects/Domain/Services/ClientUninstallCommandBuilder.js";
import { GetProjectInstalledClientsResultDto } from "/js/Modules/Projects/Application/GetProjectInstalledClients/GetProjectInstalledClientsResultDto.js";
import { ProjectsReaderHttpRepository } from "/js/Modules/Projects/Infrastructure/Repositories/ProjectsReaderHttpRepository.js";
import { ProjectsException } from "/js/Modules/Projects/Domain/Exceptions/ProjectsException.js";

/**
 * Antes de borrar un proyecto: donde esta instalado el siem-client de cada uno de sus agentes (host y ruta). Sin ruta
 * informada (cliente anterior a 0.4.0), la del instalador por defecto de su sistema.
 */
export class GetProjectInstalledClientsService {

    #projectsReaderHttpRepository;
    #clientUninstallCommandBuilder;

    constructor() {
        this.#projectsReaderHttpRepository = ProjectsReaderHttpRepository.getInstance();
        this.#clientUninstallCommandBuilder = ClientUninstallCommandBuilder.getInstance();
    }

    /**
     * @returns {GetProjectInstalledClientsService}
     */
    static getInstance() {
        return new GetProjectInstalledClientsService();
    }

    /**
     * @param {import("./GetProjectInstalledClientsDto.js").GetProjectInstalledClientsDto} getProjectInstalledClientsDto
     * @returns {Promise<GetProjectInstalledClientsResultDto>}
     * @throws {ProjectsException}
     */
    async invoke(getProjectInstalledClientsDto) {
        if (!getProjectInstalledClientsDto.getProjectUuid()) {
            ProjectsException.badRequestCustom([ProjectsMessageEnum.PROJECT_UUID_IS_REQUIRED]);
        }

        const apiResponse = await this.#projectsReaderHttpRepository.getProjectDetailByProjectUuid(
            getProjectInstalledClientsDto.getProjectUuid(), getProjectInstalledClientsDto.getDashboardToken()
        );
        if (!apiResponse.status) {
            ProjectsException.fromApiResponse(apiResponse);
        }
        const agents = apiResponse.data?.[ProjectsKeyEnum.AGENTS] ?? [];
        return GetProjectInstalledClientsResultDto.fromPrimitives({
            projectUuid: getProjectInstalledClientsDto.getProjectUuid(),
            installedClients: agents.map((agent) => this.#getInstalledClient(agent)),
        });
    }

    #getInstalledClient(agent) {
        const hostOs = String(agent[ProjectsKeyEnum.HOST_OS] ?? "").trim();
        const clientPath = String(agent[ProjectsKeyEnum.CLIENT_PATH] ?? "").trim();
        return {
            agentName: agent[ProjectsKeyEnum.AGENT_NAME],
            hostName: agent[ProjectsKeyEnum.HOST_NAME],
            hostOs,
            hostIp: agent[ProjectsKeyEnum.HOST_IP],
            clientPath: this.#clientUninstallCommandBuilder.getClientPathOrDefault(hostOs, clientPath),
            isDefaultClientPath: clientPath === "",
            hasConnected: hostOs !== "",
        };
    }
}
