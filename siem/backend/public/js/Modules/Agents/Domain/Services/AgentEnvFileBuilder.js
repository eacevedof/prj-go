const ENV_APP_ENV = "APP_ENV=production";
const ENV_ENDPOINT_URL_KEY = "APP_SIEM_ENDPOINT_URL";
const ENV_API_TOKEN_KEY = "APP_SIEM_API_TOKEN";

/**
 * El .env que va junto al binario del agente en el servidor: a donde envia (endpoint) y con que token. Lo usan el
 * bloque del token tras un alta o una renovacion y los pasos de instalacion de Descargas. Funcion pura.
 */
export class AgentEnvFileBuilder {

    /**
     * @returns {AgentEnvFileBuilder}
     */
    static getInstance() {
        return new AgentEnvFileBuilder();
    }

    /**
     * @param {string} endpointUrl url de ingesta completa
     * @param {string} apiToken el del agente (o un marcador si aun no lo hay)
     * @returns {string} el contenido del .env, una clave por linea
     */
    getEnvFile(endpointUrl, apiToken) {
        return [
            ENV_APP_ENV,
            `${ENV_ENDPOINT_URL_KEY}=${endpointUrl}`,
            `${ENV_API_TOKEN_KEY}=${apiToken}`,
        ].join("\n");
    }
}
