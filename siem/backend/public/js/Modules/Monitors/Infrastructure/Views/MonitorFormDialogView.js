import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";

import { MonitorDuplicateReasonEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorDuplicateReasonEnum.js";
import { MonitorsEventEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsEventEnum.js";
import { MonitorsKeyEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsKeyEnum.js";
import { MonitorsTextEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsTextEnum.js";
import {
    INTERVAL_MONITOR_TYPES, METRIC_MONITOR_TYPES, MONITOR_SEVERITIES, MONITOR_TYPE_LABELS, MONITOR_TYPES,
    MonitorDefaultEnum, MonitorTypeEnum,
} from "/js/Modules/Monitors/Domain/Enums/MonitorTypeEnum.js";
import { MonitorDuplicateFinder } from "/js/Modules/Monitors/Domain/Services/MonitorDuplicateFinder.js";
import { MonitorIntervalResolver } from "/js/Modules/Monitors/Domain/Services/MonitorIntervalResolver.js";
import { MonitorsTableView } from "/js/Modules/Monitors/Infrastructure/Views/MonitorsTableView.js";

const CSS_HIDDEN = "hidden";
// ejemplo de ruta del campo path en los monitores de lineas (en disco, la ruta por defecto)
const LINES_PATH_PLACEHOLDER = "/var/log/nginx";
// que campos de config enseña el formulario para cada tipo
const CONFIG_FIELDS_BY_TYPE = Object.freeze({
    [MonitorTypeEnum.DISK]: ["path"],
    [MonitorTypeEnum.NETWORK]: ["interface"],
    [MonitorTypeEnum.FOLDER]: ["path", "pattern"],
    [MonitorTypeEnum.LOG_PATTERN]: ["path", "pattern", "match"],
    [MonitorTypeEnum.CONNECTIONS]: ["connections"],
    [MonitorTypeEnum.INFRA_VERSIONS]: ["infra"],
});

/**
 * Modal de "Monitores" (<dialog>, el mismo para alta y edicion) cuyo bloque de config cambia con el tipo. El ambito lo
 * fija desde donde se abre: la fila de un agente ("Crear monitor"), el boton de "todos los agentes" o "Editar" (el que
 * ya tenia; lo pide la tabla con EDIT_MONITOR_REQUESTED). Mientras se escribe avisa si el monitor estaria repetido
 * (MonitorDuplicateFinder) y no deja enviarlo. El refresco no lo toca: lo que se este escribiendo no se pierde. Los
 * avisos del camino feliz van encima de la tabla (MonitorsTableView, que tambien dice como se ve un monitor).
 * Una sola instancia: guarda las referencias al DOM, el proyecto y sus monitores.
 */
export class MonitorFormDialogView {

    static #instance = null;

    #dispatcher;
    #htmler;
    #textFormatter;
    #monitorDuplicateFinder;
    #monitorIntervalResolver;
    #monitorsTableView;
    #elements = {};
    #projectUuid = "";
    #monitorsByUuid = new Map();
    #isBusy = false;
    #hasDuplicate = false;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#monitorDuplicateFinder = MonitorDuplicateFinder.getInstance();
        this.#monitorIntervalResolver = MonitorIntervalResolver.getInstance();
        this.#monitorsTableView = MonitorsTableView.getInstance();
    }

    /**
     * @returns {MonitorFormDialogView}
     */
    static getInstance() {
        MonitorFormDialogView.#instance ??= new MonitorFormDialogView();
        return MonitorFormDialogView.#instance;
    }

    init() {
        this.#loadElements();
        this.#loadSelectOptions();
        this.#renderFormByType();
        this.#elements.selectMonitorType.addEventListener("change", () => {
            // en el alta, cada tipo abre con su intervalo por defecto (connections, 30 s; infra_versions, 6 h; el resto, 60 s)
            this.#elements.inputMonitorInterval.value = String(this.#monitorIntervalResolver.getDefaultIntervalSeconds(this.#elements.selectMonitorType.value));
            this.#renderFormByType();
        });
        this.#elements.formMonitor.addEventListener("input", () => this.#renderDuplicate());
        this.#elements.formMonitor.addEventListener("change", () => this.#renderDuplicate());
        this.#elements.formMonitor.addEventListener("submit", (event) => this.#onSubmit(event));
        this.#elements.buttonMonitorCancel.addEventListener("click", () => this.closeDialog());
        this.#elements.buttonMonitorClose.addEventListener("click", () => this.closeDialog());
        this.#elements.buttonMonitorCreateAll.addEventListener("click", () => this.openCreateDialogForAllAgents());
    }

    /**
     * El proyecto que se esta viendo. Al cambiar de proyecto, el modal se cierra; en un refresco, no.
     * @param {string} projectUuid
     */
    renderProject(projectUuid) {
        if (projectUuid === this.#projectUuid) return;
        this.#projectUuid = projectUuid;
        this.#monitorsByUuid = new Map();
        this.closeDialog();
    }

    /**
     * Los monitores del proyecto, para avisar de repetidos.
     * @param {Object[]} monitors tal cual los devuelve la API (claves snake_case)
     */
    renderMonitors(monitors) {
        this.#monitorsByUuid = new Map(monitors.map((monitor) => [monitor[MonitorsKeyEnum.MONITOR_UUID], monitor]));
        // otro pudo crear o borrar uno mientras el modal estaba abierto
        if (this.#elements.dialogMonitor.open) this.#renderDuplicate();
    }

    /**
     * Modal de alta en un agente ("Crear monitor" de su fila): el ambito queda fijado a ese agente.
     * @param {string} agentUuid
     * @param {string} agentName
     */
    openCreateDialogInAgent(agentUuid, agentName) {
        this.#openCreateDialog(agentUuid, agentName, this.#textFormatter.getFormatted(MonitorsTextEnum.FORM_TITLE_CREATE_IN_AGENT, agentName));
    }

    /**
     * Modal de alta para todos los agentes del proyecto (boton de la tarjeta o "Crear monitor" del menu).
     */
    openCreateDialogForAllAgents() {
        this.#openCreateDialog("", "", MonitorsTextEnum.FORM_TITLE_CREATE_FOR_ALL_AGENTS);
    }

    /**
     * "Crear monitor" fuera del detalle de un proyecto (menu, desplegable Crear, pantalla Monitores): alta para todos
     * los agentes con el desplegable "Proyecto" (obligatorio) en el proyecto del menu o, sin el, en "— elige proyecto —".
     * @param {string} projectUuid el elegido en el menu; "" = ninguno
     */
    openCreateDialogForAnyProject(projectUuid = "") {
        this.openCreateDialogForAllAgents();
        const select = this.#elements.selectMonitorProject;
        select.value = [...select.options].some((option) => option.value === projectUuid) ? projectUuid : "";
        select.focus();
    }

    /**
     * Modal de edicion ("Editar" de la tabla): el tipo y el ambito quedan fijos.
     * @param {Object} monitor tal cual lo devuelve la API
     */
    openEditDialog(monitor) {
        const monitorFormPrimitives = this.#monitorsTableView.getFormPrimitivesOfMonitor(monitor);
        this.resetForm();
        this.#elements.hiddenMonitorUuid.value = monitorFormPrimitives.monitorUuid;
        this.#elements.selectMonitorType.value = monitorFormPrimitives.monitorType;
        // el tipo y el ambito de un monitor no cambian: se borra y se crea otro
        this.#elements.selectMonitorType.disabled = true;
        this.#renderScope(monitorFormPrimitives.agentUuid, monitor[MonitorsKeyEnum.AGENT_NAME] ?? "");
        this.#elements.inputMonitorName.value = monitorFormPrimitives.monitorName;
        this.#elements.checkboxMonitorEnabled.checked = monitorFormPrimitives.isEnabled;
        this.#elements.inputMonitorInterval.value = monitorFormPrimitives.intervalSeconds;
        this.#elements.inputMonitorWarning.value = monitorFormPrimitives.warningThreshold;
        this.#elements.inputMonitorCritical.value = monitorFormPrimitives.criticalThreshold;
        this.#elements.inputMonitorPath.value = monitorFormPrimitives.path;
        this.#elements.inputMonitorInterface.value = monitorFormPrimitives.interface;
        this.#elements.inputMonitorPattern.value = monitorFormPrimitives.pattern;
        this.#elements.checkboxMonitorRecursive.checked = monitorFormPrimitives.isRecursive;
        this.#elements.inputMonitorMatch.value = monitorFormPrimitives.match;
        this.#elements.selectMonitorSeverity.value = monitorFormPrimitives.severity;
        this.#elements.checkboxMonitorLoopback.checked = monitorFormPrimitives.isLoopbackIncluded;
        this.#elements.inputMonitorIgnoreProcesses.value = monitorFormPrimitives.ignoreProcesses;
        this.#elements.inputMonitorIgnorePorts.value = monitorFormPrimitives.ignorePorts;
        this.#elements.checkboxMonitorDocker.checked = monitorFormPrimitives.isDockerIncluded;
        this.#elements.checkboxMonitorNative.checked = monitorFormPrimitives.isNativeIncluded;
        this.#elements.h2MonitorForm.textContent = this.#textFormatter.getFormatted(MonitorsTextEnum.FORM_TITLE_UPDATE, monitorFormPrimitives.monitorName);
        this.#elements.buttonMonitorSubmit.textContent = MonitorsTextEnum.SUBMIT_UPDATE;
        this.#renderFormByType();
        this.#monitorsTableView.renderMessage("");
        this.#showDialog();
        this.#elements.inputMonitorName.focus();
    }

    closeDialog() {
        if (typeof this.#elements.dialogMonitor.close === "function") {
            this.#elements.dialogMonitor.close();
            return;
        }
        this.#elements.dialogMonitor.removeAttribute("open");
    }

    /**
     * @param {string[]} errors del formulario (los de la API, como el 409 de repetido, incluidos)
     */
    renderFormErrors(errors) {
        this.#renderText(this.#elements.pMonitorFormErrors, errors.join(" · "));
    }

    /**
     * Guardado: se cierra el modal y se avisa encima de la tabla.
     * @param {string} message
     */
    renderSaved(message) {
        this.closeDialog();
        this.resetForm();
        this.#monitorsTableView.renderMessage(message);
    }

    /**
     * Guardando: el boton de enviar se desactiva para no mandarlo dos veces.
     */
    renderBusy() {
        this.#isBusy = true;
        this.#renderSubmitState();
    }

    /**
     * Ya respondio la API: el boton vuelve a depender solo del aviso de duplicado.
     */
    renderIdle() {
        this.#isBusy = false;
        this.#renderSubmitState();
    }

    resetForm() {
        this.#elements.formMonitor.reset();
        this.#elements.hiddenMonitorUuid.value = "";
        this.#elements.selectMonitorType.disabled = false;
        this.#elements.inputMonitorInterval.value = String(this.#monitorIntervalResolver.getDefaultIntervalSeconds(this.#elements.selectMonitorType.value));
        this.#elements.checkboxMonitorEnabled.checked = true;
        this.#elements.h2MonitorForm.textContent = MonitorsTextEnum.FORM_TITLE_CREATE;
        this.#elements.buttonMonitorSubmit.textContent = MonitorsTextEnum.SUBMIT_CREATE;
        this.#renderScope("", "");
        this.renderFormErrors([]);
        this.#renderFormByType();
    }

    /**
     * Los proyectos del desplegable "Proyecto" del alta para todos (los da el menu, A->Z), tras "— elige proyecto —".
     * @param {{projectUuid: string, projectName: string}[]} projectOptions
     */
    renderProjects(projectOptions) {
        const h = this.#htmler;
        const select = this.#elements.selectMonitorProject;
        const selectedProjectUuid = select.value || this.#projectUuid;
        select.innerHTML = `<option value="">${h.getEscaped(MonitorsTextEnum.PICK_PROJECT)}</option>` + projectOptions
            .map((option) => `<option value="${h.getEscaped(option.projectUuid)}">${h.getEscaped(option.projectName)}</option>`)
            .join("");
        if (projectOptions.some((option) => option.projectUuid === selectedProjectUuid)) select.value = selectedProjectUuid;
    }

    /**
     * @param {string} agentUuid "" = para todos los agentes
     * @param {string} agentName
     * @param {string} formTitle
     */
    #openCreateDialog(agentUuid, agentName, formTitle) {
        this.resetForm();
        this.#renderScope(agentUuid, agentName);
        this.#elements.h2MonitorForm.textContent = formTitle;
        this.#monitorsTableView.renderMessage("");
        this.#showDialog();
        this.#elements.selectMonitorType.focus();
    }

    #loadElements() {
        this.#elements = {
            buttonMonitorCreateAll: document.getElementById("button-monitor-create-all"),
            dialogMonitor: document.getElementById("dialog-monitor"),
            h2MonitorForm: document.getElementById("h2-monitor-form"),
            formMonitor: document.getElementById("form-monitor"),
            hiddenMonitorUuid: document.getElementById("hidden-monitor-uuid"),
            hiddenMonitorAgentUuid: document.getElementById("hidden-monitor-agent-uuid"),
            strongMonitorScope: document.getElementById("strong-monitor-scope"),
            divMonitorFieldProject: document.getElementById("div-monitor-field-project"),
            selectMonitorProject: document.getElementById("select-monitor-project"),
            selectMonitorType: document.getElementById("select-monitor-type"),
            inputMonitorName: document.getElementById("input-monitor-name"),
            checkboxMonitorEnabled: document.getElementById("checkbox-monitor-enabled"),
            divMonitorIntervalFields: document.getElementById("div-monitor-interval-fields"),
            divMonitorFieldWarning: document.getElementById("div-monitor-field-warning"),
            divMonitorFieldCritical: document.getElementById("div-monitor-field-critical"),
            inputMonitorInterval: document.getElementById("input-monitor-interval"),
            inputMonitorWarning: document.getElementById("input-monitor-warning"),
            inputMonitorCritical: document.getElementById("input-monitor-critical"),
            spanMonitorThresholdUnit: document.getElementById("span-monitor-threshold-unit"),
            divMonitorFieldPath: document.getElementById("div-monitor-field-path"),
            inputMonitorPath: document.getElementById("input-monitor-path"),
            divMonitorFieldInterface: document.getElementById("div-monitor-field-interface"),
            inputMonitorInterface: document.getElementById("input-monitor-interface"),
            divMonitorFieldPattern: document.getElementById("div-monitor-field-pattern"),
            inputMonitorPattern: document.getElementById("input-monitor-pattern"),
            checkboxMonitorRecursive: document.getElementById("checkbox-monitor-recursive"),
            divMonitorFieldMatch: document.getElementById("div-monitor-field-match"),
            inputMonitorMatch: document.getElementById("input-monitor-match"),
            selectMonitorSeverity: document.getElementById("select-monitor-severity"),
            divMonitorFieldConnections: document.getElementById("div-monitor-field-connections"),
            checkboxMonitorLoopback: document.getElementById("checkbox-monitor-loopback"),
            inputMonitorIgnoreProcesses: document.getElementById("input-monitor-ignore-processes"),
            inputMonitorIgnorePorts: document.getElementById("input-monitor-ignore-ports"),
            divMonitorFieldInfra: document.getElementById("div-monitor-field-infra"),
            checkboxMonitorDocker: document.getElementById("checkbox-monitor-docker"),
            checkboxMonitorNative: document.getElementById("checkbox-monitor-native"),
            pMonitorDuplicate: document.getElementById("p-monitor-duplicate"),
            buttonMonitorSubmit: document.getElementById("button-monitor-submit"),
            buttonMonitorCancel: document.getElementById("button-monitor-cancel"),
            buttonMonitorClose: document.getElementById("button-monitor-close"),
            pMonitorFormErrors: document.getElementById("p-monitor-form-errors"),
        };
    }

    #loadSelectOptions() {
        this.#elements.selectMonitorType.innerHTML = MONITOR_TYPES
            .map((monitorType) => `<option value="${monitorType}">${this.#htmler.getEscaped(MONITOR_TYPE_LABELS[monitorType])}</option>`).join("");
        this.#elements.selectMonitorSeverity.innerHTML = `<option value="">${this.#htmler.getEscaped(MonitorsTextEnum.SEVERITY_FROM_BACKEND)}</option>`
            + MONITOR_SEVERITIES.map((severity) => `<option value="${severity}">${severity}</option>`).join("");
    }

    #showDialog() {
        // <dialog>: modal nativo (foco atrapado, Esc cierra); sin soporte, al menos visible
        if (typeof this.#elements.dialogMonitor.showModal === "function") {
            if (!this.#elements.dialogMonitor.open) this.#elements.dialogMonitor.showModal();
            return;
        }
        this.#elements.dialogMonitor.setAttribute("open", "");
    }

    /**
     * Ambito fijo del modal. El desplegable "Proyecto" solo sale en el alta para todos los agentes (el de un agente es
     * el de su agente y al editar no cambia); por defecto, el proyecto que se esta viendo.
     */
    #renderScope(agentUuid, agentName) {
        this.#elements.hiddenMonitorAgentUuid.value = agentUuid;
        this.#elements.strongMonitorScope.textContent = agentUuid ? (agentName || agentUuid) : MonitorsTextEnum.ALL_AGENTS;
        const isProjectChoosable = !agentUuid && !this.#elements.hiddenMonitorUuid.value;
        this.#elements.divMonitorFieldProject.classList.toggle(CSS_HIDDEN, !isProjectChoosable);
        // obligatorio solo cuando se ve: oculto (monitor de un agente, edicion) bloquearia el envio
        this.#elements.selectMonitorProject.required = isProjectChoosable;
        if ([...this.#elements.selectMonitorProject.options].some((option) => option.value === this.#projectUuid)) {
            this.#elements.selectMonitorProject.value = this.#projectUuid;
        }
    }

    /**
     * @returns {string} el proyecto del monitor: el del desplegable si se ve (alta para todos), si no el que se ve
     */
    #getFormProjectUuid() {
        const isProjectChoosable = !this.#elements.divMonitorFieldProject.classList.contains(CSS_HIDDEN);
        return isProjectChoosable ? this.#elements.selectMonitorProject.value : this.#projectUuid;
    }

    /**
     * Solo los campos que usa el tipo elegido: intervalo en metricas, connections e infra_versions, umbrales solo en
     * metricas, y la config propia de cada uno.
     */
    #renderFormByType() {
        const monitorType = this.#elements.selectMonitorType.value;
        const configFields = CONFIG_FIELDS_BY_TYPE[monitorType] ?? [];
        const isMetric = METRIC_MONITOR_TYPES.includes(monitorType);
        this.#elements.divMonitorIntervalFields.classList.toggle(CSS_HIDDEN, !INTERVAL_MONITOR_TYPES.includes(monitorType));
        this.#elements.divMonitorFieldWarning.classList.toggle(CSS_HIDDEN, !isMetric);
        this.#elements.divMonitorFieldCritical.classList.toggle(CSS_HIDDEN, !isMetric);
        this.#elements.divMonitorFieldConnections.classList.toggle(CSS_HIDDEN, !configFields.includes("connections"));
        this.#elements.divMonitorFieldInfra.classList.toggle(CSS_HIDDEN, !configFields.includes("infra"));
        this.#elements.divMonitorFieldPath.classList.toggle(CSS_HIDDEN, !configFields.includes("path"));
        this.#elements.divMonitorFieldInterface.classList.toggle(CSS_HIDDEN, !configFields.includes("interface"));
        this.#elements.divMonitorFieldPattern.classList.toggle(CSS_HIDDEN, !configFields.includes("pattern"));
        this.#elements.divMonitorFieldMatch.classList.toggle(CSS_HIDDEN, !configFields.includes("match"));
        this.#elements.spanMonitorThresholdUnit.textContent = this.#monitorsTableView.getUnit(monitorType);
        this.#elements.inputMonitorPath.placeholder = monitorType === MonitorTypeEnum.DISK ? MonitorDefaultEnum.DISK_PATH : LINES_PATH_PLACEHOLDER;
        this.#renderDuplicate();
    }

    /**
     * Si lo que hay en el modal chocaria con un monitor ya creado: aviso con cual y por que, y el boton desactivado.
     */
    #renderDuplicate() {
        const formPrimitives = this.#getFormPrimitives();
        // en otro proyecto (desplegable del alta para todos) no se tienen sus monitores: alli lo valida el backend
        const projectMonitors = formPrimitives.projectUuid === this.#projectUuid ? [...this.#monitorsByUuid.values()] : [];
        const duplicate = this.#monitorDuplicateFinder.getDuplicate(projectMonitors, {
            monitorUuid: formPrimitives.monitorUuid,
            monitorType: formPrimitives.monitorType,
            monitorName: formPrimitives.monitorName,
            agentUuid: formPrimitives.agentUuid,
            config: {
                path: formPrimitives.path,
                interface: formPrimitives.interface,
                pattern: formPrimitives.pattern,
                match: formPrimitives.match,
            },
        });
        this.#hasDuplicate = duplicate !== null;
        this.#renderText(this.#elements.pMonitorDuplicate, duplicate ? this.#getDuplicateText(duplicate) : "");
        this.#renderSubmitState();
    }

    #getDuplicateText(duplicate) {
        const monitor = duplicate.monitor;
        if (duplicate.reason === MonitorDuplicateReasonEnum.NAME) {
            return `Repetido: ya hay un monitor que se llama ${monitor[MonitorsKeyEnum.MONITOR_NAME]} en este proyecto. Elige otro nombre.`;
        }
        const scope = monitor[MonitorsKeyEnum.AGENT_UUID] ? `el agente ${monitor[MonitorsKeyEnum.AGENT_NAME] || monitor[MonitorsKeyEnum.AGENT_UUID]}` : MonitorsTextEnum.ALL_AGENTS;
        const configLabel = this.#monitorsTableView.getConfigLabel(monitor);
        return `Repetido: ${monitor[MonitorsKeyEnum.MONITOR_NAME]} (${monitor[MonitorsKeyEnum.MONITOR_TYPE]}${configLabel ? ` ${configLabel}` : ""}) ya vigila lo mismo en ${scope}.`
            + " Edita ese monitor en vez de crear otro.";
    }

    #renderSubmitState() {
        this.#elements.buttonMonitorSubmit.disabled = this.#isBusy || this.#hasDuplicate;
    }

    /**
     * Lo que hay ahora en el modal, como los primitivos de CreateMonitorDto / UpdateMonitorDto.
     */
    #getFormPrimitives() {
        return {
            projectUuid: this.#getFormProjectUuid(),
            monitorUuid: this.#elements.hiddenMonitorUuid.value,
            monitorType: this.#elements.selectMonitorType.value,
            monitorName: this.#elements.inputMonitorName.value,
            agentUuid: this.#elements.hiddenMonitorAgentUuid.value,
            isEnabled: this.#elements.checkboxMonitorEnabled.checked,
            intervalSeconds: this.#elements.inputMonitorInterval.value,
            warningThreshold: this.#elements.inputMonitorWarning.value,
            criticalThreshold: this.#elements.inputMonitorCritical.value,
            path: this.#elements.inputMonitorPath.value,
            interface: this.#elements.inputMonitorInterface.value,
            pattern: this.#elements.inputMonitorPattern.value,
            isRecursive: this.#elements.checkboxMonitorRecursive.checked,
            match: this.#elements.inputMonitorMatch.value,
            severity: this.#elements.selectMonitorSeverity.value,
            isLoopbackIncluded: this.#elements.checkboxMonitorLoopback.checked,
            ignoreProcesses: this.#elements.inputMonitorIgnoreProcesses.value,
            ignorePorts: this.#elements.inputMonitorIgnorePorts.value,
            isDockerIncluded: this.#elements.checkboxMonitorDocker.checked,
            isNativeIncluded: this.#elements.checkboxMonitorNative.checked,
        };
    }

    #onSubmit(event) {
        event.preventDefault();
        this.renderFormErrors([]);
        this.#renderDuplicate();
        if (this.#hasDuplicate) return;

        const monitorFormPrimitives = this.#getFormPrimitives();
        this.#dispatcher.dispatch(
            monitorFormPrimitives.monitorUuid ? MonitorsEventEnum.UPDATE_MONITOR_REQUESTED : MonitorsEventEnum.CREATE_MONITOR_REQUESTED,
            monitorFormPrimitives
        );
    }

    #renderText(element, text) {
        element.textContent = text;
        element.classList.toggle(CSS_HIDDEN, text === "");
    }
}
