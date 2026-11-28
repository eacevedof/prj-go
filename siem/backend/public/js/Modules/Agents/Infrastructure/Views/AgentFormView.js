import { RouteHashEnum } from "/js/Modules/Shared/Domain/Enums/RouteHashEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";

import { AgentsEventEnum } from "/js/Modules/Agents/Domain/Enums/AgentsEventEnum.js";
import { AgentsIngestEnum } from "/js/Modules/Agents/Domain/Enums/AgentsIngestEnum.js";
import { AgentsKeyEnum } from "/js/Modules/Agents/Domain/Enums/AgentsKeyEnum.js";
import { AgentsTextEnum } from "/js/Modules/Agents/Domain/Enums/AgentsTextEnum.js";
import { AgentEnvFileBuilder } from "/js/Modules/Agents/Domain/Services/AgentEnvFileBuilder.js";

const CSS_HIDDEN = "hidden";

/**
 * Formulario plegable "Crear agente" del detalle de un proyecto (patron task-js, como el de proyectos): el mismo para
 * editar (agent_uuid oculto; en edicion aparece "Activo"), foco en el nombre al desplegar, Ctrl+Enter guarda.
 * Tras un alta enseña el api_token UNA sola vez: el token (con Copiar) y el .env ya montado (endpoint + token). Ese
 * bloque no se repinta con el refresco y solo desaparece al cerrarlo o al cambiar de proyecto; no se guarda en ningun
 * sitio. Una sola instancia: guarda las referencias al DOM, el proyecto que se esta viendo y el id que se edita.
 */
export class AgentFormView {

    static #instance = null;

    #dispatcher;
    #htmler;
    #textFormatter;
    #agentEnvFileBuilder;
    #elements = {};
    #projectUuid = "";
    // agent_id del agente que se edita (va en el titulo); "" = alta
    #editingAgentId = "";
    // proyecto del agente cuyo token esta a la vista: si el alta fue en otro proyecto y se salta a el, no se pierde
    #tokenProjectUuid = "";
    // evento del alta: el normal o, abierta desde Descargas, el que devuelve el token al asistente
    #createRequestedEvent = AgentsEventEnum.CREATE_AGENT_REQUESTED;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#agentEnvFileBuilder = AgentEnvFileBuilder.getInstance();
    }

    /**
     * @returns {AgentFormView}
     */
    static getInstance() {
        AgentFormView.#instance ??= new AgentFormView();
        return AgentFormView.#instance;
    }

    init() {
        this.#elements = {
            buttonAgentNew: document.getElementById("button-agent-new"),
            dialogAgent: document.getElementById("dialog-agent"),
            h2AgentForm: document.getElementById("h2-agent-form"),
            buttonAgentClose: document.getElementById("button-agent-close"),
            formAgent: document.getElementById("form-agent"),
            hiddenAgentUuid: document.getElementById("hidden-agent-uuid"),
            divAgentFieldProject: document.getElementById("div-agent-field-project"),
            selectAgentProject: document.getElementById("select-agent-project"),
            inputAgentName: document.getElementById("input-agent-name"),
            inputAgentHeartbeat: document.getElementById("input-agent-heartbeat"),
            divAgentFieldEnabled: document.getElementById("div-agent-field-enabled"),
            checkboxAgentEnabled: document.getElementById("checkbox-agent-enabled"),
            buttonAgentSubmit: document.getElementById("button-agent-submit"),
            buttonAgentCancel: document.getElementById("button-agent-cancel"),
            pAgentFormErrors: document.getElementById("p-agent-form-errors"),
            divAgentToken: document.getElementById("div-agent-token"),
            divAgentTokenContent: document.getElementById("div-agent-token-content"),
            buttonAgentTokenHide: document.getElementById("button-agent-token-hide"),
        };
        this.#elements.buttonAgentNew.addEventListener("click", () => this.openCreate());
        this.#elements.buttonAgentClose.addEventListener("click", () => this.reset());
        // Esc cierra el modal sin pasar por reset: al cerrarse por cualquier via, vuelve a alta
        this.#elements.dialogAgent.addEventListener("close", () => this.#clear());
        this.#elements.inputAgentName.addEventListener("input", () => this.#onAgentNameInput());
        this.#elements.formAgent.addEventListener("submit", (event) => this.#onAgentSubmit(event));
        this.#elements.formAgent.addEventListener("keydown", (event) => this.#onAgentFormKeydown(event));
        this.#elements.buttonAgentCancel.addEventListener("click", () => this.reset());
        this.#elements.buttonAgentTokenHide.addEventListener("click", () => this.#hideToken());
        this.#renderFormMode();
    }

    /**
     * El proyecto que se esta viendo. Al cambiar de proyecto se vacia todo (el token de otro proyecto no se queda a la
     * vista); en un refresco del mismo, nada cambia.
     * @param {string} projectUuid
     */
    renderProject(projectUuid) {
        if (projectUuid === this.#projectUuid) return;
        this.#projectUuid = projectUuid;
        this.reset();
        if (projectUuid !== this.#tokenProjectUuid) this.#hideToken();
    }

    /**
     * Los proyectos del desplegable "Proyecto" del alta (los da el menu, A->Z), tras "— elige proyecto —". Se mantiene
     * el elegido si sigue existiendo; si no, el que se esta viendo; nunca otro por su cuenta.
     * @param {{projectUuid: string, projectName: string}[]} projectOptions
     */
    renderProjects(projectOptions) {
        const h = this.#htmler;
        const select = this.#elements.selectAgentProject;
        const selectedProjectUuid = select.value || this.#projectUuid;
        select.innerHTML = `<option value="">${h.getEscaped(AgentsTextEnum.PICK_PROJECT)}</option>` + projectOptions
            .map((option) => `<option value="${h.getEscaped(option.projectUuid)}">${h.getEscaped(option.projectName)}</option>`)
            .join("");
        if (projectOptions.some((option) => option.projectUuid === selectedProjectUuid)) select.value = selectedProjectUuid;
    }

    /**
     * Vacio, cerrado y en modo alta.
     */
    reset() {
        if (this.#elements.dialogAgent.open) this.#elements.dialogAgent.close();
        this.#clear();
    }

    // el formulario vacio y en alta, con el proyecto que se esta viendo (sin tocar si el modal esta abierto)
    #clear() {
        this.#elements.formAgent.reset();
        this.#elements.hiddenAgentUuid.value = "";
        this.#editingAgentId = "";
        this.#createRequestedEvent = AgentsEventEnum.CREATE_AGENT_REQUESTED;
        if ([...this.#elements.selectAgentProject.options].some((option) => option.value === this.#projectUuid)) {
            this.#elements.selectAgentProject.value = this.#projectUuid;
        }
        this.#renderFormMode();
        this.renderErrors([]);
        this.renderIdle();
    }

    /**
     * "Crear agente" (boton y menu): vacio, en modo alta, abierto y con el foco en el nombre.
     * @param {string} projectUuid el proyecto del menu, para el desplegable si no se esta en el detalle de uno
     */
    openCreate(projectUuid = "") {
        this.reset();
        // desde el menu (Crear, pantalla Agentes): manda el proyecto elegido en el menu, aunque #clear haya dejado
        // puesto el que se esta viendo; sin el (boton del detalle), el que se esta viendo
        const select = this.#elements.selectAgentProject;
        if (projectUuid && [...select.options].some((option) => option.value === projectUuid)) select.value = projectUuid;
        this.#openDialog();
    }

    /**
     * "Crear agente" de Descargas: el mismo modal de alta; al crear, el token vuelve al asistente de instalacion.
     */
    openCreateForInstall() {
        this.reset();
        this.#createRequestedEvent = AgentsEventEnum.CREATE_AGENT_FOR_INSTALL_REQUESTED;
        this.#openDialog();
    }

    /**
     * Si se estaba editando ese agente (lo acaban de borrar), el modal se cierra.
     * @param {string} agentUuid
     */
    resetIfEditing(agentUuid) {
        if (this.#elements.hiddenAgentUuid.value !== agentUuid) return;
        this.reset();
    }

    /**
     * "Editar" en la tabla: el agente entra en el formulario y se abre el modal con el foco en el nombre.
     * @param {Object} agent tal cual lo da el detalle del proyecto (snake_case)
     */
    renderAgent(agent) {
        this.#elements.hiddenAgentUuid.value = String(agent[AgentsKeyEnum.AGENT_UUID] ?? "");
        this.#editingAgentId = String(agent[AgentsKeyEnum.AGENT_ID] ?? "");
        this.#elements.inputAgentName.value = String(agent[AgentsKeyEnum.AGENT_NAME] ?? "");
        this.#elements.inputAgentHeartbeat.value = String(agent[AgentsKeyEnum.HEARTBEAT_INTERVAL_SECONDS] ?? "");
        this.#elements.checkboxAgentEnabled.checked = agent[AgentsKeyEnum.IS_ENABLED] !== false;
        this.#renderFormMode();
        this.renderErrors([]);
        this.#openDialog();
    }

    /**
     * Alta hecha: modal cerrado y vacio, y el bloque del token en el detalle (una sola vez).
     * @param {{projectUuid: string, agentName: string, apiToken: string, endpointUrl: string}} agent el recien creado;
     *     endpointUrl: la url de ingesta segun el backend (vacia = la de esta misma origin)
     */
    renderCreated(agent) {
        this.reset();
        this.#renderToken(agent, `<strong>${this.#htmler.getEscaped(this.#textFormatter.getFormatted(AgentsTextEnum.TOKEN_CREATED_HEADLINE, agent.agentName))}</strong>`);
    }

    /**
     * Token renovado desde la fila del agente: el mismo bloque que tras el alta, con el token nuevo (una sola vez).
     * @param {{projectUuid: string, agentName: string, apiToken: string, endpointUrl: string}} agent
     */
    renderRenewedToken(agent) {
        this.#renderToken(agent, `<strong>${this.#htmler.getEscaped(this.#textFormatter.getFormatted(AgentsTextEnum.TOKEN_RENEWED_HEADLINE, agent.agentName))}</strong> ${this.#htmler.getEscaped(AgentsTextEnum.TOKEN_RENEWED_PREVIOUS_INVALID)}`);
    }

    /**
     * El token (con Copiar) y el .env ya montado; no se repinta con el refresco y no se guarda en ningun sitio.
     * @param {{projectUuid: string, apiToken: string, endpointUrl: string}} agent
     * @param {string} htmlHeadline ya escapado
     */
    #renderToken(agent, htmlHeadline) {
        this.#tokenProjectUuid = agent.projectUuid;
        const h = this.#htmler;
        const endpointUrl = agent.endpointUrl || `${window.location.origin}${AgentsIngestEnum.INGEST_PATH}`;
        const envFile = this.#agentEnvFileBuilder.getEnvFile(endpointUrl, agent.apiToken);
        this.#elements.divAgentTokenContent.innerHTML = `
            <p>${htmlHeadline} Este token <strong>no se vuelve a mostrar</strong>: cópialo ahora. Si lo pierdes, renuévalo
                desde la fila del agente («Renovar token») y pon el nuevo en el <code>.env</code> del servidor.</p>
            <p>${h.getCopyableValue(agent.apiToken)}</p>
            <p class="muted">El fichero <code>.env</code> que va junto al binario en el servidor (no hace falta nada más:
                lo que se vigila lo descarga el agente de este panel):</p>
            ${h.getCodeBlock(envFile, ".env")}
            <p>Binarios y pasos de instalación: <a href="${RouteHashEnum.DOWNLOADS}">Descargas</a>.</p>`;
        this.#elements.divAgentToken.classList.remove(CSS_HIDDEN);
    }

    /**
     * @param {string[]} errors
     */
    renderErrors(errors) {
        this.#elements.pAgentFormErrors.textContent = errors.join(" · ");
        this.#elements.pAgentFormErrors.classList.toggle(CSS_HIDDEN, errors.length === 0);
    }

    // guardando: sin volver a enviar ni cerrar hasta que conteste la API
    renderBusy() {
        this.#elements.buttonAgentSubmit.disabled = true;
        this.#elements.buttonAgentCancel.disabled = true;
    }

    renderIdle() {
        this.#elements.buttonAgentSubmit.disabled = false;
        this.#elements.buttonAgentCancel.disabled = false;
    }

    #hideToken() {
        this.#tokenProjectUuid = "";
        this.#elements.divAgentTokenContent.innerHTML = "";
        this.#elements.divAgentToken.classList.add(CSS_HIDDEN);
    }

    /**
     * En el alta el nombre se escribe ya en formato slug (web-01): es el nombre del servidor y va en rutas y comandos.
     * Al editar no se toca: puede venir de antes con mayusculas.
     */
    #onAgentNameInput() {
        if (this.#editingAgentId !== "") return;
        const input = this.#elements.inputAgentName;
        const slug = this.#textFormatter.getSlug(input.value);
        if (slug !== input.value) input.value = slug;
    }

    #openDialog() {
        if (typeof this.#elements.dialogAgent.showModal === "function") {
            if (!this.#elements.dialogAgent.open) this.#elements.dialogAgent.showModal();
        }
        else {
            this.#elements.dialogAgent.setAttribute("open", "");
        }
        this.#elements.inputAgentName.focus();
    }

    /**
     * Ctrl+Enter (Cmd+Enter) guarda desde cualquier campo; requestSubmit pasa por #onAgentSubmit.
     */
    #onAgentFormKeydown(event) {
        if (event.key !== "Enter" || !(event.ctrlKey || event.metaKey)) return;

        event.preventDefault();
        this.#elements.formAgent.requestSubmit();
    }

    #onAgentSubmit(event) {
        event.preventDefault();
        this.renderErrors([]);
        this.renderBusy();
        const agentUuid = this.#elements.hiddenAgentUuid.value;
        if (!agentUuid) {
            this.#dispatcher.dispatch(this.#createRequestedEvent, {
                projectUuid: this.#elements.selectAgentProject.value || this.#projectUuid,
                agentName: this.#elements.inputAgentName.value,
                heartbeatIntervalSeconds: this.#elements.inputAgentHeartbeat.value,
            });
            return;
        }
        this.#dispatcher.dispatch(AgentsEventEnum.UPDATE_AGENT_REQUESTED, {
            agentUuid,
            agentName: this.#elements.inputAgentName.value,
            heartbeatIntervalSeconds: this.#elements.inputAgentHeartbeat.value,
            isEnabled: this.#elements.checkboxAgentEnabled.checked,
        });
    }

    /**
     * Alta: "Crear agente", sin "Activo" y con el desplegable de proyecto. Edicion: "Editar agente #4", con "Activo".
     */
    #renderFormMode() {
        const isEditing = this.#editingAgentId !== "";
        this.#elements.h2AgentForm.textContent = isEditing
            ? this.#textFormatter.getFormatted(AgentsTextEnum.FORM_TITLE_UPDATE, this.#editingAgentId)
            : AgentsTextEnum.FORM_TITLE_CREATE;
        this.#elements.buttonAgentSubmit.textContent = isEditing ? AgentsTextEnum.SUBMIT_UPDATE : AgentsTextEnum.SUBMIT_CREATE;
        this.#elements.divAgentFieldEnabled.classList.toggle(CSS_HIDDEN, !isEditing);
        this.#elements.divAgentFieldProject.classList.toggle(CSS_HIDDEN, isEditing);
        // obligatorio solo cuando se ve: oculto (al editar) bloquearia el envio
        this.#elements.selectAgentProject.required = !isEditing;
    }
}
