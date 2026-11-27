/**
 * Resultado del caso de uso: donde esta instalado el siem-client de cada agente del proyecto, para quitarlo a mano
 * antes de borrar. clientPath ya resuelto: el informado o, sin el, el del instalador por defecto (isDefaultClientPath).
 * hasConnected = false: el agente nunca envio nada (no se sabe ni su sistema).
 */
export class GetProjectInstalledClientsResultDto {

    #projectUuid;
    #installedClients;

    /**
     * @param {Object} primitives
     */
    constructor(primitives) {
        this.#projectUuid = String(primitives.projectUuid ?? "").trim();
        this.#installedClients = (Array.isArray(primitives.installedClients) ? primitives.installedClients : [])
            .map((installedClient) => Object.freeze({
                agentName: String(installedClient.agentName ?? "").trim(),
                hostName: String(installedClient.hostName ?? "").trim(),
                hostOs: String(installedClient.hostOs ?? "").trim(),
                hostIp: String(installedClient.hostIp ?? "").trim(),
                clientPath: String(installedClient.clientPath ?? "").trim(),
                isDefaultClientPath: installedClient.isDefaultClientPath === true,
                hasConnected: installedClient.hasConnected === true,
            }));
    }

    /**
     * @param {Object} primitives
     * @returns {GetProjectInstalledClientsResultDto}
     */
    static fromPrimitives(primitives = {}) {
        return new GetProjectInstalledClientsResultDto(primitives);
    }

    /**
     * @returns {string}
     */
    getProjectUuid() {
        return this.#projectUuid;
    }

    /**
     * @returns {{agentName: string, hostName: string, hostOs: string, hostIp: string, clientPath: string,
     *     isDefaultClientPath: boolean, hasConnected: boolean}[]}
     */
    getInstalledClients() {
        return this.#installedClients;
    }
}
