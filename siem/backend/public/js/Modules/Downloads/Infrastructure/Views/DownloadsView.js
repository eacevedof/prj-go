import { IconEnum } from "/js/Modules/Shared/Domain/Enums/IconEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { NumberFormatter } from "/js/Modules/Shared/Infrastructure/Components/NumberFormatter.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";

import { AgentsIngestEnum } from "/js/Modules/Agents/Domain/Enums/AgentsIngestEnum.js";
import { AgentsKeyEnum } from "/js/Modules/Agents/Domain/Enums/AgentsKeyEnum.js";

import { DownloadsEventEnum } from "/js/Modules/Downloads/Domain/Enums/DownloadsEventEnum.js";
import { DownloadsOsEnum } from "/js/Modules/Downloads/Domain/Enums/DownloadsOsEnum.js";
import { DownloadsTextEnum } from "/js/Modules/Downloads/Domain/Enums/DownloadsTextEnum.js";
import { InstallInstructionsBuilder } from "/js/Modules/Downloads/Domain/Services/InstallInstructionsBuilder.js";

const CSS_HIDDEN = "hidden";
const AGENT_MODE_NEW = "new";
const AGENT_MODE_EXISTING = "existing";
const MACOS_SHELL = "zsh";
const ACTION_ASK_RENEW_TOKEN = "ask-renew-token";
const ACTION_CONFIRM_RENEW_TOKEN = "confirm-renew-token";
const ACTION_CANCEL_RENEW_TOKEN = "cancel-renew-token";

/**
 * Descargas: asistente para instalar un agente en 2 pasos. 1 - el agente: crearlo aqui mismo (su token entra directo
 * en los comandos; el nombre se escribe en formato slug) o pegar el token de uno que ya existe; 2 - instalar: arriba el
 * sistema del servidor (Linux, Windows, macOS, con su icono) y debajo la instalacion asistida en una linea
 * (install.sh / install.ps1) y, plegado, el paso a paso manual con "copiar todo". El token solo vive en esta vista: no
 * se guarda ni se envia. Un agente que ya existe se elige del desplegable (la API no da su token: en BD solo queda el
 * hash; los comandos van sin token y el instalador conserva el del .env de su servidor), y si es un servidor nuevo se le
 * renueva el token aqui mismo (confirmado en linea: el anterior deja de valer); o se pega su token, que manda sobre los
 * dos. Una sola instancia.
 */
export class DownloadsView {

    static #instance = null;

    #dispatcher;
    #htmler;
    #numberFormatter;
    #textFormatter;
    #installInstructionsBuilder;
    #elements = {};
    #endpointUrl = "";
    #downloads = [];
    #installers = [];
    #selectedOs = DownloadsOsEnum.LINUX;
    #agentMode = AGENT_MODE_NEW;
    // el token del agente creado en este asistente (y su nombre): manda sobre el campo de pegar
    #createdAgent = null;
    // todos los agentes de todos los proyectos (GET /api/v1/agents, snake_case), para el desplegable de "Ya existe"
    #agents = [];
    // token renovado desde "Ya existe" ({agentUuid, agentName, apiToken}): vale mientras ese agente siga elegido
    #renewedAgent = null;
    #isRenewConfirming = false;
    #isManualOpen = false;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#numberFormatter = NumberFormatter.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#installInstructionsBuilder = InstallInstructionsBuilder.getInstance();
    }

    /**
     * @returns {DownloadsView}
     */
    static getInstance() {
        DownloadsView.#instance ??= new DownloadsView();
        return DownloadsView.#instance;
    }

    init() {
        this.#elements = {
            pDownloadsErrors: document.getElementById("p-downloads-errors"),
            divDownloadsOrigin: document.getElementById("div-downloads-origin"),
            divDownloadsOs: document.getElementById("div-downloads-os"),
            buttonAgentNew: document.getElementById("button-downloads-agent-new"),
            buttonAgentExisting: document.getElementById("button-downloads-agent-existing"),
            divDownloadsAgentNew: document.getElementById("div-downloads-agent-new"),
            buttonDownloadsAgentCreate: document.getElementById("button-downloads-agent-create"),
            divDownloadsAgentExisting: document.getElementById("div-downloads-agent-existing"),
            selectDownloadsAgent: document.getElementById("select-downloads-agent"),
            inputDownloadsToken: document.getElementById("input-downloads-token"),
            divDownloadsTokenStatus: document.getElementById("div-downloads-token-status"),
            divDownloadsInstall: document.getElementById("div-downloads-install"),
        };
        this.#elements.divDownloadsOs.addEventListener("click", (event) => this.#onOsClick(event));
        [this.#elements.buttonAgentNew, this.#elements.buttonAgentExisting].forEach((button) => {
            button.addEventListener("click", () => this.#setAgentMode(button.dataset.agentMode));
        });
        // el alta abre el modal de agente (CreateInstallAgentController); el token vuelve por renderCreatedAgent
        this.#elements.buttonDownloadsAgentCreate.addEventListener("click", () => {
            this.#dispatcher.dispatch(DownloadsEventEnum.CREATE_AGENT_REQUESTED);
        });
        this.#elements.inputDownloadsToken.addEventListener("input", () => this.#renderTokenAndInstall());
        this.#elements.selectDownloadsAgent.addEventListener("change", () => {
            this.#isRenewConfirming = false;
            this.#renderTokenAndInstall();
        });
        this.#elements.divDownloadsTokenStatus.addEventListener("click", (event) => this.#onTokenStatusClick(event));
        // <details> del paso a paso: que un repintado (cambiar de sistema, pegar el token) no lo cierre
        this.#elements.divDownloadsInstall.addEventListener("toggle", (event) => {
            if (event.target instanceof HTMLDetailsElement && event.target.dataset.manual) {
                this.#isManualOpen = event.target.open;
            }
        }, true);
    }

    /**
     * @param {string} endpointUrl la url de ingesta segun el backend; vacia = la de esta misma origin
     * @param {Object[]} downloads binarios tal cual los devuelve la API
     * @param {Object[]} installers instaladores asistidos tal cual los devuelve la API
     */
    renderDownloads(endpointUrl, downloads, installers) {
        this.#endpointUrl = endpointUrl || `${window.location.origin}${AgentsIngestEnum.INGEST_PATH}`;
        this.#downloads = downloads;
        this.#installers = installers;
        if (!downloads.some((download) => download.os === this.#selectedOs) && downloads.length) {
            this.#selectedOs = downloads[0].os;
        }
        this.renderErrors([]);
        this.#renderOrigin();
        this.#renderOsButtons();
        this.#setAgentMode(this.#agentMode);
    }

    /**
     * El desplegable de "Ya existe": agrupado por proyecto (la API ya los da ordenados por proyecto y nombre). Conserva
     * el elegido si sigue existiendo.
     * @param {Object[]} agents tal cual los da GET /api/v1/agents
     */
    renderAgents(agents) {
        const h = this.#htmler;
        const select = this.#elements.selectDownloadsAgent;
        const selectedUuid = select.value;
        this.#agents = agents;
        const agentsByProjectName = new Map();
        agents.forEach((agent) => {
            const projectName = agent[AgentsKeyEnum.PROJECT_NAME] ?? "";
            if (!agentsByProjectName.has(projectName)) agentsByProjectName.set(projectName, []);
            agentsByProjectName.get(projectName).push(agent);
        });
        select.innerHTML = `<option value="">${h.getEscaped(DownloadsTextEnum.AGENT_PLACEHOLDER)}</option>` +
            [...agentsByProjectName].map(([projectName, projectAgents]) => `<optgroup label="${h.getEscaped(projectName)}">
                ${projectAgents.map((agent) => `<option value="${h.getEscaped(agent[AgentsKeyEnum.AGENT_UUID])}">${h.getEscaped(
                    [agent[AgentsKeyEnum.AGENT_NAME], agent[AgentsKeyEnum.HOST_NAME]].filter(Boolean).join(" · ")
                )}</option>`).join("")}
            </optgroup>`).join("");
        select.value = this.#getAgent(selectedUuid) ? selectedUuid : "";
        this.#renderTokenAndInstall();
    }

    /**
     * Token renovado desde "Ya existe": entra en los comandos mientras ese agente siga elegido y se ensena esta vez.
     * @param {{agentUuid: string, agentName: string, apiToken: string, endpointUrl: string}} agent
     */
    renderRenewedAgent(agent) {
        this.#renewedAgent = { agentUuid: agent.agentUuid, agentName: agent.agentName, apiToken: agent.apiToken };
        if (agent.endpointUrl) this.#endpointUrl = agent.endpointUrl;
        this.#isRenewConfirming = false;
        this.#renderTokenAndInstall();
    }

    /**
     * La renovacion fallo: fuera la confirmacion (y su boton deshabilitado); el error lo pinta renderErrors.
     */
    renderRenewTokenFailed() {
        this.#isRenewConfirming = false;
        this.#renderTokenStatus();
    }

    /**
     * Alta hecha en el modal de agente abierto desde aqui: su token entra en los comandos (modo "Crear uno nuevo").
     * @param {{agentName: string, apiToken: string, endpointUrl: string}} agent el recien creado
     */
    renderCreatedAgent(agent) {
        this.#createdAgent = { agentName: agent.agentName, apiToken: agent.apiToken };
        if (agent.endpointUrl) this.#endpointUrl = agent.endpointUrl;
        this.#setAgentMode(AGENT_MODE_NEW);
    }

    /**
     * @param {string[]} errors
     */
    renderErrors(errors) {
        this.#elements.pDownloadsErrors.textContent = errors.join(" · ");
        this.#elements.pDownloadsErrors.classList.toggle(CSS_HIDDEN, errors.length === 0);
    }

    /**
     * Al salir de sesion: fuera los tokens (el creado y el pegado) y los comandos que los llevaban.
     */
    reset() {
        this.#createdAgent = null;
        this.#renewedAgent = null;
        this.#isRenewConfirming = false;
        this.#agents = [];
        this.#elements.selectDownloadsAgent.innerHTML = "";
        this.#elements.inputDownloadsToken.value = "";
        this.#elements.divDownloadsInstall.innerHTML = "";
        this.#elements.divDownloadsTokenStatus.innerHTML = "";
        this.#downloads = [];
        this.#installers = [];
    }

    #onTokenStatusClick(event) {
        const actionButton = event.target.closest("[data-action]");
        if (!actionButton) return;
        switch (actionButton.dataset.action) {
            case ACTION_ASK_RENEW_TOKEN:
                this.#isRenewConfirming = true;
                this.#renderTokenStatus();
                return;
            case ACTION_CANCEL_RENEW_TOKEN:
                this.#isRenewConfirming = false;
                this.#renderTokenStatus();
                return;
            case ACTION_CONFIRM_RENEW_TOKEN: {
                const selectedAgent = this.#getSelectedAgent();
                if (!selectedAgent) return;
                actionButton.disabled = true;
                this.renderErrors([]);
                this.#dispatcher.dispatch(DownloadsEventEnum.RENEW_TOKEN_REQUESTED, {
                    agentUuid: selectedAgent[AgentsKeyEnum.AGENT_UUID],
                });
                return;
            }
        }
    }

    #onOsClick(event) {
        const button = event.target.closest("[data-os]");
        if (!button) return;
        this.#selectedOs = button.dataset.os;
        this.#renderOsButtons();
        this.#renderInstall();
    }

    #setAgentMode(agentMode) {
        this.#agentMode = agentMode === AGENT_MODE_EXISTING ? AGENT_MODE_EXISTING : AGENT_MODE_NEW;
        const isNew = this.#agentMode === AGENT_MODE_NEW;
        this.#elements.buttonAgentNew.setAttribute("aria-checked", String(isNew));
        this.#elements.buttonAgentExisting.setAttribute("aria-checked", String(!isNew));
        this.#elements.divDownloadsAgentNew.classList.toggle(CSS_HIDDEN, !isNew);
        this.#elements.divDownloadsAgentExisting.classList.toggle(CSS_HIDDEN, isNew);
        this.#renderTokenAndInstall();
    }

    /**
     * El token que va en los comandos: el del agente creado aqui (modo nuevo) o el pegado (modo existente).
     * @returns {string}
     */
    #getApiToken() {
        if (this.#agentMode === AGENT_MODE_NEW) return this.#createdAgent?.apiToken ?? "";
        return this.#elements.inputDownloadsToken.value.trim() || this.#getRenewedAgent()?.apiToken || "";
    }

    /**
     * @returns {Object|null} el agente elegido en "Ya existe" (null en "Crear uno nuevo" o sin elegir)
     */
    #getSelectedAgent() {
        if (this.#agentMode !== AGENT_MODE_EXISTING) return null;
        return this.#getAgent(this.#elements.selectDownloadsAgent.value);
    }

    /**
     * @returns {{agentUuid: string, agentName: string, apiToken: string}|null} el renovado, si es el agente elegido
     */
    #getRenewedAgent() {
        const selectedAgent = this.#getSelectedAgent();
        if (!selectedAgent || this.#renewedAgent?.agentUuid !== selectedAgent[AgentsKeyEnum.AGENT_UUID]) return null;
        return this.#renewedAgent;
    }

    /**
     * @param {string} agentUuid
     * @returns {Object|null} el agente del desplegable con ese uuid
     */
    #getAgent(agentUuid) {
        if (!agentUuid) return null;
        return this.#agents.find((agent) => agent[AgentsKeyEnum.AGENT_UUID] === agentUuid) ?? null;
    }

    #renderTokenAndInstall() {
        this.#renderTokenStatus();
        this.#renderInstall();
    }

    #renderTokenStatus() {
        const h = this.#htmler;
        const status = this.#elements.divDownloadsTokenStatus;
        if (this.#agentMode === AGENT_MODE_NEW && this.#createdAgent) {
            const agentCreatedText = this.#textFormatter.getFormatted(DownloadsTextEnum.AGENT_CREATED, this.#createdAgent.agentName);
            status.innerHTML = `<p class="notice"><strong>${h.getEscaped(agentCreatedText)}</strong>
                ${h.getEscaped(DownloadsTextEnum.AGENT_CREATED_TOKEN_NOTE)}</p>
                <p>${h.getCopyableValue(this.#createdAgent.apiToken)}</p>`;
            return;
        }
        if (this.#elements.inputDownloadsToken.value.trim() && this.#agentMode === AGENT_MODE_EXISTING) {
            status.innerHTML = `<p class="status status-ok">${h.getEscaped(DownloadsTextEnum.TOKEN_READY)}</p>`;
            return;
        }
        const renewedAgent = this.#getRenewedAgent();
        if (renewedAgent) {
            const tokenRenewedText = this.#textFormatter.getFormatted(DownloadsTextEnum.TOKEN_RENEWED, renewedAgent.agentName);
            status.innerHTML = `<p class="notice"><strong>${h.getEscaped(tokenRenewedText)}</strong>
                ${h.getEscaped(DownloadsTextEnum.TOKEN_RENEWED_NOTE)}</p>
                <p>${h.getCopyableValue(renewedAgent.apiToken)}</p>`;
            return;
        }
        const selectedAgent = this.#getSelectedAgent();
        if (selectedAgent) {
            const where = [selectedAgent[AgentsKeyEnum.HOST_NAME], selectedAgent[AgentsKeyEnum.CLIENT_PATH]].filter(Boolean).join(" · ");
            const agentSelectedText = this.#textFormatter.getFormatted(
                DownloadsTextEnum.AGENT_SELECTED, selectedAgent[AgentsKeyEnum.AGENT_NAME], where ? ` (${where})` : ""
            );
            status.innerHTML = `<p class="status status-ok">${h.getEscaped(agentSelectedText)}</p>
                <p class="muted">${h.getEscaped(DownloadsTextEnum.AGENT_SELECTED_NOTE)}</p>
                <p>${this.#getHtmlRenewToken()}</p>`;
            return;
        }
        status.innerHTML = `<p class="status">${h.getEscaped(DownloadsTextEnum.TOKEN_MISSING)}</p>`;
    }

    // "Renovar token y usarlo" del agente elegido, con la confirmacion en linea (igual que en la tabla de agentes)
    #getHtmlRenewToken() {
        const h = this.#htmler;
        if (!this.#isRenewConfirming) {
            return `<button type="button" class="button button-small button-edit" data-action="${ACTION_ASK_RENEW_TOKEN}">${h.getIcon(IconEnum.SHIELD)}${h.getEscaped(DownloadsTextEnum.RENEW_TOKEN)}</button>`;
        }
        return `<span class="confirm">${h.getEscaped(DownloadsTextEnum.CONFIRM_RENEW_TOKEN)}
            <button type="button" class="button button-small button-primary" data-action="${ACTION_CONFIRM_RENEW_TOKEN}">${h.getIcon(IconEnum.SHIELD)}${h.getEscaped(DownloadsTextEnum.CONFIRM_RENEW_TOKEN_YES)}</button>
            <button type="button" class="button button-small" data-action="${ACTION_CANCEL_RENEW_TOKEN}">${h.getEscaped(DownloadsTextEnum.CONFIRM_CANCEL)}</button></span>`;
    }

    /**
     * La direccion que usaran los servidores: la del backend (APP_BASE_URL, de donde sale la url de ingesta). La
     * descarga y el .env usan la misma, aunque el panel se este viendo por otra (un tunel, localhost).
     * @returns {string} p. ej. https://siem.dominio.com
     */
    #getServerOrigin() {
        if (!URL.canParse(this.#endpointUrl)) return window.location.origin;
        return new URL(this.#endpointUrl).origin;
    }

    #renderOrigin() {
        const h = this.#htmler;
        const serverOrigin = this.#getServerOrigin();
        this.#elements.divDownloadsOrigin.innerHTML = serverOrigin === window.location.origin ? "" :
            `<p class="warning-note">Estás viendo el panel en <code>${h.getEscaped(window.location.origin)}</code>, pero el backend está
                configurado como <code>${h.getEscaped(serverOrigin)}</code> (<code>APP_BASE_URL</code> de su <code>.env</code>). Los
                comandos usan esa dirección: comprueba que los servidores llegan a ella.</p>`;
    }

    #renderOsButtons() {
        const h = this.#htmler;
        if (this.#downloads.length === 0) {
            this.#elements.divDownloadsOs.innerHTML = "";
            return;
        }
        this.#elements.divDownloadsOs.innerHTML = this.#downloads.map((download) => {
            const isSelected = download.os === this.#selectedOs;
            const iconId = DownloadsOsEnum.ICONS[download.os];
            return `<button type="button" class="tab" role="radio" aria-checked="${isSelected}" data-os="${h.getEscaped(download.os)}">
                ${iconId ? `<svg class="icon" aria-hidden="true"><use href="#${h.getEscaped(iconId)}"/></svg>` : ""}
                ${h.getEscaped(DownloadsTextEnum.OS_LABELS[download.os] ?? download.os)} <span class="tab-sub">${h.getEscaped(download.arch)}</span></button>`;
        }).join("");
    }

    #renderInstall() {
        const h = this.#htmler;
        if (this.#downloads.length === 0) {
            this.#elements.divDownloadsInstall.innerHTML = `<p class="empty">Aún no hay binarios publicados. Se generan con
                <code>cd siem/client &amp;&amp; make dist</code>, que los deja en <code>backend/public/downloads/</code> junto a los
                instaladores.</p>`;
            return;
        }
        const download = this.#downloads.find((osDownload) => osDownload.os === this.#selectedOs) ?? this.#downloads[0];
        const serverOrigin = this.#getServerOrigin();
        const apiToken = this.#getApiToken();
        const installer = this.#installInstructionsBuilder.getInstallerCommand(download.os, serverOrigin, apiToken);
        const steps = this.#installInstructionsBuilder.getSteps(download, serverOrigin, this.#endpointUrl, apiToken);
        const installerFiles = this.#installers.filter((installerFile) => String(installerFile.os).split(",").includes(download.os));

        this.#elements.divDownloadsInstall.innerHTML = `
            <section class="panel install-panel">
                <h3>2.1 Instalación asistida <span class="badge badge-ok">recomendada</span></h3>
                <p>Copia y pega en el servidor${download.os === DownloadsOsEnum.WINDOWS ? ", en un PowerShell abierto como administrador" : ""}:</p>
                ${h.getCodeBlock(installer.code, installer.language)}
                <ol class="does">${DownloadsTextEnum.INSTALLER_DOES.map((installerStep) => `<li>${h.getEscaped(installerStep)}</li>`).join("")}</ol>
                ${installerFiles.length ? `<p class="muted">O descarga ${download.os === DownloadsOsEnum.WINDOWS
                    ? "los dos ficheros, déjalos juntos y haz doble clic en <code>install.bat</code>"
                    : "el instalador y lánzalo con <code>sudo sh install.sh</code>"}:
                    ${installerFiles.map((installerFile) => `<a href="${h.getEscaped(installerFile.url)}" download>${h.getEscaped(installerFile.file_name)}</a>`).join(" · ")}</p>` : ""}
            </section>

            <section class="panel">
                <div class="panel-head">
                    <h3>2.2 El binario</h3>
                    <span class="badge badge-version">v${h.getEscaped(download.version)}</span>
                    <a class="button button-small button-primary panel-actions" href="${h.getEscaped(download.url)}" download>Descargar ${h.getEscaped(download.file_name)}</a>
                </div>
                <dl class="facts">
                    <dt>Tamaño</dt><dd>${this.#numberFormatter.getBytes(download.size_bytes)}</dd>
                    <dt>sha256</dt><dd>${h.getCopyableValue(download.sha256)}</dd>
                </dl>
            </section>

            <details class="panel manual" data-manual="1" ${this.#isManualOpen ? "open" : ""}>
                <summary><h3>2.3 Paso a paso, sin instalador (${steps.length} pasos)</h3></summary>
                ${h.getCodeBlock(this.#installInstructionsBuilder.getFullScript(steps), `todo junto · ${steps[0]?.language ?? ""}`)}
                <ol class="steps">${steps.map((step, index) => `<li>
                    <h3>2.3.${index + 1} ${h.getEscaped(step.title)}</h3>
                    <p class="muted">${h.getEscaped(step.description)}</p>
                    ${h.getCodeBlock(step.code, step.language)}
                </li>`).join("")}</ol>
            </details>
            ${download.os === DownloadsOsEnum.MACOS ? this.#getHtmlMacosTroubleshooting() : ""}`;
    }

    // macOS: binario compilado sin Mac, sin firmar ni probar en uno: los fallos esperables, a la vista
    #getHtmlMacosTroubleshooting() {
        const h = this.#htmler;
        return `<section class="panel troubleshooting">
            <h3>2.4 ${h.getEscaped(DownloadsTextEnum.MACOS_TROUBLESHOOTING_TITLE)}</h3>
            <p class="muted">${h.getEscaped(DownloadsTextEnum.MACOS_TROUBLESHOOTING_INTRO)}</p>
            <ol class="steps">${DownloadsTextEnum.MACOS_TROUBLESHOOTING.map((macosProblem, index) => `<li>
                <h3>2.4.${index + 1} ${h.getEscaped(macosProblem.problem)}</h3>
                <p>${h.getEscaped(macosProblem.fix)}</p>
                ${macosProblem.code ? h.getCodeBlock(macosProblem.code, MACOS_SHELL) : ""}
            </li>`).join("")}</ol>
        </section>`;
    }
}
