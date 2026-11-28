import { IconEnum } from "/js/Modules/Shared/Domain/Enums/IconEnum.js";
import { LocaleEnum } from "/js/Modules/Shared/Domain/Enums/LocaleEnum.js";
import { DateTimer } from "/js/Modules/Shared/Infrastructure/Components/DateTimer.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";

import { MonitorDuplicateReasonEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorDuplicateReasonEnum.js";
import { MonitorsEventEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsEventEnum.js";
import { MonitorsFilterEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsFilterEnum.js";
import { MonitorsKeyEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsKeyEnum.js";
import { MonitorsTextEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsTextEnum.js";
import {
    INTERVAL_MONITOR_TYPES, METRIC_MONITOR_TYPES, MONITOR_SEVERITIES, MONITOR_TYPE_LABELS, MONITOR_TYPES,
    MonitorDefaultEnum, MonitorListLimitEnum, MonitorTypeEnum, PERCENT_MONITOR_TYPES,
} from "/js/Modules/Monitors/Domain/Enums/MonitorTypeEnum.js";
import { MonitorDuplicateFinder } from "/js/Modules/Monitors/Domain/Services/MonitorDuplicateFinder.js";
import { MonitorIntervalResolver } from "/js/Modules/Monitors/Domain/Services/MonitorIntervalResolver.js";

const CSS_HIDDEN = "hidden";
// pastilla de Estado de la tabla (clase badge-* y texto)
const BADGE_ENABLED = "enabled";
const BADGE_DISABLED = "disabled";
const ACTION_EDIT = "edit";
const ACTION_TOGGLE = "toggle";
const ACTION_ASK_DELETE = "ask-delete";
const ACTION_CONFIRM_DELETE = "confirm-delete";
const ACTION_CANCEL_DELETE = "cancel-delete";
// filtros de la tabla: espera del buscador
const FILTER_TEXT_DEBOUNCE_MS = 250;
const UNIT_PERCENT = "%";
const UNIT_MBIT = "Mbit/s";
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
// como se ven las listas de connections en la tabla y en el formulario
const LIST_JOINER = `${MonitorListLimitEnum.SEPARATOR} `;

/**
 * "Monitores" del detalle de un proyecto: los recursos a vigilar (cpu, memoria, disco, gpu, red, carpetas, patrones
 * de log). Tabla con su monitor_uuid (segunda columna), ambito, umbrales y ultimo valor por agente; y un modal (<dialog>, el
 * mismo para alta y edicion) cuyo bloque de config cambia con el tipo. El ambito lo fija desde donde se abre: la fila
 * de un agente ("Crear monitor"), el boton de "todos los agentes" o "Editar" (el que ya tenia). Mientras se escribe
 * avisa si el monitor estaria repetido (MonitorDuplicateFinder) y no deja enviarlo. El refresco solo repinta la tabla:
 * lo que se este escribiendo no se pierde. Borrar pide un segundo clic en la propia fila.
 * Una sola instancia: guarda las referencias al DOM, el proyecto y los monitores pintados.
 */
export class MonitorsView {

    static #instance = null;

    #dateTimer;
    #dispatcher;
    #htmler;
    #textFormatter;
    #monitorDuplicateFinder;
    #monitorIntervalResolver;
    #elements = {};
    #projectUuid = "";
    #monitorsByUuid = new Map();
    #pendingDeleteMonitorUuid = "";
    #isBusy = false;
    #hasDuplicate = false;
    #filterTextTimeoutId = null;
    // los que cumplen los filtros (FilterMonitorsController): los que pinta la tabla
    #filteredMonitors = [];

    constructor() {
        this.#dateTimer = DateTimer.getInstance();
        this.#dispatcher = Dispatcher.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#monitorDuplicateFinder = MonitorDuplicateFinder.getInstance();
        this.#monitorIntervalResolver = MonitorIntervalResolver.getInstance();
    }

    /**
     * @returns {MonitorsView}
     */
    static getInstance() {
        MonitorsView.#instance ??= new MonitorsView();
        return MonitorsView.#instance;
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
        this.#elements.divMonitorsTable.addEventListener("click", (event) => this.#onTableClick(event));
        this.#elements.formMonitorsFilters.addEventListener("submit", (event) => event.preventDefault());
        this.#elements.inputFilterMonitorText.addEventListener("input", () => this.#onFilterTextInput());
        [this.#elements.selectFilterMonitorScope, this.#elements.selectFilterMonitorType, this.#elements.selectFilterMonitorEnabled]
            .forEach((select) => select.addEventListener("change", () => this.#dispatchFiltersChanged()));
        this.#elements.buttonClearMonitorsFilters.addEventListener("click", () => this.#onClearFiltersClick());
    }

    /**
     * El proyecto que se esta viendo. Al cambiar de proyecto, tabla y modal se vacian; en un refresco, no.
     * @param {string} projectUuid
     */
    renderProject(projectUuid) {
        if (projectUuid === this.#projectUuid) return;
        this.#projectUuid = projectUuid;
        this.#pendingDeleteMonitorUuid = "";
        this.#monitorsByUuid = new Map();
        this.#filteredMonitors = [];
        this.#elements.formMonitorsFilters.reset();
        this.#elements.divMonitorsTable.innerHTML = "";
        this.closeDialog();
        this.renderMessage("");
        this.renderErrors([]);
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

    closeDialog() {
        if (typeof this.#elements.dialogMonitor.close === "function") {
            this.#elements.dialogMonitor.close();
            return;
        }
        this.#elements.dialogMonitor.removeAttribute("open");
    }

    /**
     * Los monitores del proyecto (para editar, avisar de repetidos y llenar los filtros). La tabla la pinta
     * renderFilteredMonitors (FilterMonitorsController, justo despues).
     * @param {Object[]} monitors tal cual los devuelve la API (claves snake_case, con states[])
     */
    renderMonitors(monitors) {
        this.#monitorsByUuid = new Map(monitors.map((monitor) => [monitor[MonitorsKeyEnum.MONITOR_UUID], monitor]));
        if (!this.#monitorsByUuid.has(this.#pendingDeleteMonitorUuid)) {
            this.#pendingDeleteMonitorUuid = "";
        }
        this.renderErrors([]);
        this.#renderFilterOptions(monitors);
        // otro pudo crear o borrar uno mientras el modal estaba abierto
        if (this.#elements.dialogMonitor.open) this.#renderDuplicate();
    }

    /**
     * @param {Object[]} filteredMonitors los que cumplen los filtros (FilterMonitorsController)
     */
    renderFilteredMonitors(filteredMonitors) {
        this.#filteredMonitors = filteredMonitors;
        this.#renderTable();
    }

    /**
     * @returns {{monitorText: string, monitorScope: string, monitorType: string, monitorEnabled: string}}
     */
    getFilters() {
        return {
            monitorText: this.#elements.inputFilterMonitorText.value,
            monitorScope: this.#elements.selectFilterMonitorScope.value,
            monitorType: this.#elements.selectFilterMonitorType.value,
            monitorEnabled: this.#elements.selectFilterMonitorEnabled.value,
        };
    }

    /**
     * Aviso del camino feliz (creado, guardado), encima de la tabla. Vacio lo oculta.
     * @param {string} message
     */
    renderMessage(message) {
        this.#renderText(this.#elements.pMonitorsMessage, message);
    }

    /**
     * @param {string[]} errors de la lista (no se pudo cargar, o fallo activar / borrar)
     */
    renderErrors(errors) {
        this.#renderText(this.#elements.pMonitorsErrors, errors.join(" · "));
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
        this.renderMessage(message);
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
     * @param {string} agentUuid "" = para todos los agentes
     * @param {string} agentName
     * @param {string} formTitle
     */
    #openCreateDialog(agentUuid, agentName, formTitle) {
        this.resetForm();
        this.#renderScope(agentUuid, agentName);
        this.#elements.h2MonitorForm.textContent = formTitle;
        this.renderMessage("");
        this.#showDialog();
        this.#elements.selectMonitorType.focus();
    }

    #loadElements() {
        this.#elements = {
            buttonMonitorCreateAll: document.getElementById("button-monitor-create-all"),
            pMonitorsMessage: document.getElementById("p-monitors-message"),
            pMonitorsErrors: document.getElementById("p-monitors-errors"),
            divMonitorsTable: document.getElementById("div-monitors-table"),
            formMonitorsFilters: document.getElementById("form-monitors-filters"),
            inputFilterMonitorText: document.getElementById("input-filter-monitor-text"),
            selectFilterMonitorScope: document.getElementById("select-filter-monitor-scope"),
            selectFilterMonitorType: document.getElementById("select-filter-monitor-type"),
            selectFilterMonitorEnabled: document.getElementById("select-filter-monitor-enabled"),
            buttonClearMonitorsFilters: document.getElementById("button-clear-monitors-filters"),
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
        this.#elements.spanMonitorThresholdUnit.textContent = this.#getUnit(monitorType);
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
        const configLabel = this.#getConfigLabel(monitor);
        return `Repetido: ${monitor[MonitorsKeyEnum.MONITOR_NAME]} (${monitor[MonitorsKeyEnum.MONITOR_TYPE]}${configLabel ? ` ${configLabel}` : ""}) ya vigila lo mismo en ${scope}.`
            + " Edita ese monitor en vez de crear otro.";
    }

    #renderSubmitState() {
        this.#elements.buttonMonitorSubmit.disabled = this.#isBusy || this.#hasDuplicate;
    }

    /**
     * La tabla con los filtros aplicados (en el front: los monitores de un proyecto son pocos). Sin monitores, ni
     * filtros: el aviso de crear el primero.
     */
    #renderTable() {
        const h = this.#htmler;
        const monitors = [...this.#monitorsByUuid.values()];
        this.#elements.formMonitorsFilters.classList.toggle(CSS_HIDDEN, monitors.length === 0);
        if (monitors.length === 0) {
            this.#elements.divMonitorsTable.innerHTML = `<p class="empty">${h.getEscaped(MonitorsTextEnum.LIST_EMPTY)}</p>`;
            return;
        }
        if (this.#filteredMonitors.length === 0) {
            this.#elements.divMonitorsTable.innerHTML = `<p class="empty">${h.getEscaped(MonitorsTextEnum.FILTER_NO_MATCHES)}</p>`;
            return;
        }
        this.#elements.divMonitorsTable.innerHTML = `<div class="table-wrap"><table class="table">
            <thead><tr>
                <th>${h.getEscaped(MonitorsTextEnum.COLUMN_UUID)}</th><th>${h.getEscaped(MonitorsTextEnum.COLUMN_SCOPE)}</th><th>${h.getEscaped(MonitorsTextEnum.COLUMN_NAME)}</th><th>${h.getEscaped(MonitorsTextEnum.COLUMN_TYPE)}</th><th>${h.getEscaped(MonitorsTextEnum.COLUMN_ENABLED)}</th>
                <th class="num">${h.getEscaped(MonitorsTextEnum.COLUMN_INTERVAL)}</th><th>${h.getEscaped(MonitorsTextEnum.COLUMN_THRESHOLDS)}</th><th>${h.getEscaped(MonitorsTextEnum.COLUMN_LAST_VALUE)}</th><th class="row-actions">${h.getEscaped(MonitorsTextEnum.COLUMN_ACTIONS)}</th>
            </tr></thead>
            <tbody>${this.#filteredMonitors.map((monitor) => this.#getRowHtml(monitor)).join("")}</tbody>
        </table></div>`;
    }

    /**
     * Opciones de los desplegables de filtro con lo que hay en la tabla (ambitos y tipos presentes); se conserva lo
     * elegido si sigue existiendo.
     */
    #renderFilterOptions(monitors) {
        const h = this.#htmler;
        const agentNamesByUuid = new Map(monitors.filter((monitor) => monitor[MonitorsKeyEnum.AGENT_UUID])
            .map((monitor) => [monitor[MonitorsKeyEnum.AGENT_UUID], monitor[MonitorsKeyEnum.AGENT_NAME] || monitor[MonitorsKeyEnum.AGENT_UUID]]));
        const scopeOptions = [
            ["", MonitorsTextEnum.FILTER_SCOPE_ANY],
            [MonitorsFilterEnum.SCOPE_ALL_AGENTS, MonitorsTextEnum.ALL_AGENTS],
            ...[...agentNamesByUuid.entries()].sort((first, second) => first[1].localeCompare(second[1], LocaleEnum.SORT)),
        ];
        const typeOptions = [
            ["", MonitorsTextEnum.FILTER_TYPE_ANY],
            ...[...new Set(monitors.map((monitor) => monitor[MonitorsKeyEnum.MONITOR_TYPE]))].sort().map((monitorType) => [monitorType, monitorType]),
        ];
        const enabledOptions = [
            ["", MonitorsTextEnum.FILTER_ENABLED_ANY],
            [MonitorsFilterEnum.ENABLED_YES, MonitorsTextEnum.FILTER_ENABLED_YES],
            [MonitorsFilterEnum.ENABLED_NO, MonitorsTextEnum.FILTER_ENABLED_NO],
        ];
        [
            [this.#elements.selectFilterMonitorScope, scopeOptions],
            [this.#elements.selectFilterMonitorType, typeOptions],
            [this.#elements.selectFilterMonitorEnabled, enabledOptions],
        ].forEach(([select, options]) => {
            const selectedValue = select.value;
            select.innerHTML = options.map(([value, label]) => `<option value="${h.getEscaped(value)}">${h.getEscaped(label)}</option>`).join("");
            select.value = options.some(([value]) => value === selectedValue) ? selectedValue : "";
        });
    }

    #onFilterTextInput() {
        clearTimeout(this.#filterTextTimeoutId);
        this.#filterTextTimeoutId = setTimeout(() => this.#dispatchFiltersChanged(), FILTER_TEXT_DEBOUNCE_MS);
    }

    #onClearFiltersClick() {
        clearTimeout(this.#filterTextTimeoutId);
        this.#elements.formMonitorsFilters.reset();
        this.#dispatchFiltersChanged();
    }

    #dispatchFiltersChanged() {
        this.#dispatcher.dispatch(MonitorsEventEnum.MONITORS_FILTERS_CHANGED, { filters: this.getFilters() });
    }

    #getRowHtml(monitor) {
        const h = this.#htmler;
        const hasInterval = INTERVAL_MONITOR_TYPES.includes(monitor[MonitorsKeyEnum.MONITOR_TYPE]);
        return `<tr class="${monitor[MonitorsKeyEnum.IS_ENABLED] ? "" : "is-disabled"}">
            <td class="nowrap"><code>${h.getEscaped(monitor[MonitorsKeyEnum.MONITOR_UUID])}</code></td>
            <td>${h.getEscaped(monitor[MonitorsKeyEnum.AGENT_UUID] ? (monitor[MonitorsKeyEnum.AGENT_NAME] || monitor[MonitorsKeyEnum.AGENT_UUID]) : MonitorsTextEnum.ALL_AGENTS)}</td>
            <td><strong>${h.getEscaped(monitor[MonitorsKeyEnum.MONITOR_NAME])}</strong><br><span class="muted mono">${h.getEscaped(this.#getConfigLabel(monitor))}</span></td>
            <td class="mono">${h.getEscaped(monitor[MonitorsKeyEnum.MONITOR_TYPE])}</td>
            <td>${h.getBadge(monitor[MonitorsKeyEnum.IS_ENABLED] ? BADGE_ENABLED : BADGE_DISABLED)}</td>
            <td class="num nowrap">${h.getEscaped(hasInterval ? this.#textFormatter.getFormatted(MonitorsTextEnum.INTERVAL_SECONDS, monitor[MonitorsKeyEnum.INTERVAL_SECONDS]) : MonitorsTextEnum.EVERY_PASS)}</td>
            <td class="nowrap">${h.getEscaped(this.#getThresholdsLabel(monitor))}</td>
            <td>${this.#getStatesHtml(monitor[MonitorsKeyEnum.STATES] ?? [])}</td>
            <td class="row-actions is-compact">${this.#getActionsHtml(monitor)}</td>
        </tr>`;
    }

    #getConfigLabel(monitor) {
        const config = monitor[MonitorsKeyEnum.CONFIG] ?? {};
        switch (monitor[MonitorsKeyEnum.MONITOR_TYPE]) {
            case MonitorTypeEnum.DISK:
                return config[MonitorsKeyEnum.PATH] || MonitorDefaultEnum.DISK_PATH;
            case MonitorTypeEnum.NETWORK:
                return config[MonitorsKeyEnum.INTERFACE]
                    ? this.#textFormatter.getFormatted(MonitorsTextEnum.CONFIG_INTERFACE, config[MonitorsKeyEnum.INTERFACE])
                    : MonitorsTextEnum.CONFIG_ALL_INTERFACES;
            case MonitorTypeEnum.FOLDER:
                return `${config[MonitorsKeyEnum.PATH] ?? ""}/${config[MonitorsKeyEnum.PATTERN] || MonitorDefaultEnum.FILE_PATTERN}${config[MonitorsKeyEnum.IS_RECURSIVE] ? MonitorsTextEnum.CONFIG_RECURSIVE : ""}`;
            case MonitorTypeEnum.LOG_PATTERN:
                return `${config[MonitorsKeyEnum.PATH] ?? ""}/${config[MonitorsKeyEnum.PATTERN] || MonitorDefaultEnum.FILE_PATTERN}${config[MonitorsKeyEnum.IS_RECURSIVE] ? MonitorsTextEnum.CONFIG_RECURSIVE : ""}`
                    + ` ~ /${config[MonitorsKeyEnum.MATCH] ?? ""}/${config[MonitorsKeyEnum.SEVERITY] ? ` → ${config[MonitorsKeyEnum.SEVERITY]}` : ""}`;
            case MonitorTypeEnum.CONNECTIONS:
                return [
                    config[MonitorsKeyEnum.IS_LOOPBACK_INCLUDED] ? MonitorsTextEnum.CONFIG_WITH_LOOPBACK : MonitorsTextEnum.CONFIG_WITHOUT_LOOPBACK,
                    (config[MonitorsKeyEnum.IGNORE_PROCESSES] ?? []).length ? this.#textFormatter.getFormatted(MonitorsTextEnum.CONFIG_IGNORE_PROCESSES, config[MonitorsKeyEnum.IGNORE_PROCESSES].join(LIST_JOINER)) : "",
                    (config[MonitorsKeyEnum.IGNORE_PORTS] ?? []).length ? this.#textFormatter.getFormatted(MonitorsTextEnum.CONFIG_IGNORE_PORTS, config[MonitorsKeyEnum.IGNORE_PORTS].join(LIST_JOINER)) : "",
                ].filter(Boolean).join(" · ");
            case MonitorTypeEnum.INFRA_VERSIONS:
                return [
                    config[MonitorsKeyEnum.IS_DOCKER_INCLUDED] !== false ? MonitorsTextEnum.INFRA_DOCKER : "",
                    config[MonitorsKeyEnum.IS_NATIVE_INCLUDED] !== false ? MonitorsTextEnum.INFRA_NATIVE : "",
                ].filter(Boolean).join(" + ") || MonitorsTextEnum.INFRA_NOTHING;
            default:
                return "";
        }
    }

    #getThresholdsLabel(monitor) {
        if (!METRIC_MONITOR_TYPES.includes(monitor[MonitorsKeyEnum.MONITOR_TYPE])) return "—";
        const unit = this.#getUnit(monitor[MonitorsKeyEnum.MONITOR_TYPE]);
        const hasWarning = monitor[MonitorsKeyEnum.WARNING_THRESHOLD] !== null && monitor[MonitorsKeyEnum.WARNING_THRESHOLD] !== undefined;
        const hasCritical = monitor[MonitorsKeyEnum.CRITICAL_THRESHOLD] !== null && monitor[MonitorsKeyEnum.CRITICAL_THRESHOLD] !== undefined;
        if (!hasWarning && !hasCritical) return MonitorsTextEnum.NO_THRESHOLD;
        return [
            hasWarning ? this.#textFormatter.getFormatted(MonitorsTextEnum.WARNING_THRESHOLD, monitor[MonitorsKeyEnum.WARNING_THRESHOLD], unit) : "",
            hasCritical ? this.#textFormatter.getFormatted(MonitorsTextEnum.CRITICAL_THRESHOLD, monitor[MonitorsKeyEnum.CRITICAL_THRESHOLD], unit) : "",
        ].filter(Boolean).join(" · ");
    }

    #getUnit(monitorType) {
        return PERCENT_MONITOR_TYPES.includes(monitorType) ? UNIT_PERCENT : UNIT_MBIT;
    }

    #getStatesHtml(states) {
        const h = this.#htmler;
        if (states.length === 0) {
            return `<span class="muted">${h.getEscaped(MonitorsTextEnum.NO_STATES)}</span>`;
        }
        return states.map((state) => `<div class="monitor-state">
            <span class="mono">${h.getEscaped(state.agent_name)}</span> ${state.last_severity ? h.getBadge(state.last_severity) : ""}
            <span class="muted mono">${h.getEscaped(this.#dateTimer.getUtcDateTime(state.last_event_at))}</span><br>
            <span class="message">${h.getEscaped(state.last_message)}</span>
        </div>`).join("");
    }

    #getActionsHtml(monitor) {
        const h = this.#htmler;
        const monitorUuid = h.getEscaped(monitor[MonitorsKeyEnum.MONITOR_UUID]);
        if (monitor[MonitorsKeyEnum.MONITOR_UUID] === this.#pendingDeleteMonitorUuid) {
            return `<span class="confirm">${h.getEscaped(MonitorsTextEnum.CONFIRM_DELETE)}
                <button type="button" class="button button-small button-danger-fill" data-action="${ACTION_CONFIRM_DELETE}" data-monitor-uuid="${monitorUuid}">${h.getIcon(IconEnum.TRASH)}${h.getEscaped(MonitorsTextEnum.CONFIRM_DELETE_YES)}</button>
                <button type="button" class="button button-small" data-action="${ACTION_CANCEL_DELETE}">${h.getEscaped(MonitorsTextEnum.CONFIRM_CANCEL)}</button></span>`;
        }
        // activar en verde (play), desactivar en ambar (pausa): el color dice a que estado pasa
        const toggleButton = monitor[MonitorsKeyEnum.IS_ENABLED]
            ? `<button type="button" class="button button-small button-icon button-disable" data-action="${ACTION_TOGGLE}" data-monitor-uuid="${monitorUuid}" title="${h.getEscaped(MonitorsTextEnum.ACTION_DISABLE)}">${h.getIcon(IconEnum.PAUSE)}<span class="sr-only">${h.getEscaped(MonitorsTextEnum.ACTION_DISABLE)}</span></button>`
            : `<button type="button" class="button button-small button-icon button-enable" data-action="${ACTION_TOGGLE}" data-monitor-uuid="${monitorUuid}" title="${h.getEscaped(MonitorsTextEnum.ACTION_ENABLE)}">${h.getIcon(IconEnum.PLAY)}<span class="sr-only">${h.getEscaped(MonitorsTextEnum.ACTION_ENABLE)}</span></button>`;
        return `<button type="button" class="button button-small button-icon button-edit" data-action="${ACTION_EDIT}" data-monitor-uuid="${monitorUuid}" title="${h.getEscaped(MonitorsTextEnum.ACTION_EDIT)}">${h.getIcon(IconEnum.EDIT)}<span class="sr-only">${h.getEscaped(MonitorsTextEnum.ACTION_EDIT)}</span></button>
            ${toggleButton}
            <button type="button" class="button button-small button-icon button-delete" data-action="${ACTION_ASK_DELETE}" data-monitor-uuid="${monitorUuid}" title="${h.getEscaped(MonitorsTextEnum.ACTION_DELETE)}">${h.getIcon(IconEnum.TRASH)}<span class="sr-only">${h.getEscaped(MonitorsTextEnum.ACTION_DELETE)}</span></button>`;
    }

    #onTableClick(event) {
        const button = event.target.closest("button[data-action]");
        if (!button) return;

        const monitor = this.#monitorsByUuid.get(button.dataset.monitorUuid ?? "");
        switch (button.dataset.action) {
            case ACTION_EDIT:
                if (monitor) this.#openEditDialog(monitor);
                return;
            case ACTION_TOGGLE:
                if (!monitor) return;
                this.#dispatcher.dispatch(MonitorsEventEnum.UPDATE_MONITOR_REQUESTED, {
                    ...this.#getFormPrimitivesOfMonitor(monitor),
                    isEnabled: !monitor[MonitorsKeyEnum.IS_ENABLED],
                    isFromTable: true,
                });
                return;
            case ACTION_CONFIRM_DELETE:
                this.#pendingDeleteMonitorUuid = "";
                this.#dispatcher.dispatch(MonitorsEventEnum.DELETE_MONITOR_REQUESTED, { monitorUuid: button.dataset.monitorUuid });
                return;
            case ACTION_ASK_DELETE:
                this.#pendingDeleteMonitorUuid = button.dataset.monitorUuid;
                break;
            default:
                this.#pendingDeleteMonitorUuid = "";
        }
        this.#renderTable();
    }

    /**
     * Un monitor de la API como los primitivos del formulario (los que entiende CreateMonitorDto / UpdateMonitorDto).
     */
    #getFormPrimitivesOfMonitor(monitor) {
        const config = monitor[MonitorsKeyEnum.CONFIG] ?? {};
        return {
            monitorUuid: monitor[MonitorsKeyEnum.MONITOR_UUID],
            monitorType: monitor[MonitorsKeyEnum.MONITOR_TYPE],
            monitorName: monitor[MonitorsKeyEnum.MONITOR_NAME],
            agentUuid: monitor[MonitorsKeyEnum.AGENT_UUID] ?? "",
            isEnabled: monitor[MonitorsKeyEnum.IS_ENABLED] === true,
            intervalSeconds: String(monitor[MonitorsKeyEnum.INTERVAL_SECONDS] ?? ""),
            warningThreshold: String(monitor[MonitorsKeyEnum.WARNING_THRESHOLD] ?? ""),
            criticalThreshold: String(monitor[MonitorsKeyEnum.CRITICAL_THRESHOLD] ?? ""),
            path: config[MonitorsKeyEnum.PATH] ?? "",
            interface: config[MonitorsKeyEnum.INTERFACE] ?? "",
            pattern: config[MonitorsKeyEnum.PATTERN] ?? "",
            isRecursive: config[MonitorsKeyEnum.IS_RECURSIVE] === true,
            match: config[MonitorsKeyEnum.MATCH] ?? "",
            severity: config[MonitorsKeyEnum.SEVERITY] ?? "",
            isLoopbackIncluded: config[MonitorsKeyEnum.IS_LOOPBACK_INCLUDED] === true,
            ignoreProcesses: (config[MonitorsKeyEnum.IGNORE_PROCESSES] ?? []).join(LIST_JOINER),
            ignorePorts: (config[MonitorsKeyEnum.IGNORE_PORTS] ?? []).join(LIST_JOINER),
            isDockerIncluded: config[MonitorsKeyEnum.IS_DOCKER_INCLUDED] !== false,
            isNativeIncluded: config[MonitorsKeyEnum.IS_NATIVE_INCLUDED] !== false,
        };
    }

    #openEditDialog(monitor) {
        const monitorFormPrimitives = this.#getFormPrimitivesOfMonitor(monitor);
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
        this.renderMessage("");
        this.#showDialog();
        this.#elements.inputMonitorName.focus();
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
