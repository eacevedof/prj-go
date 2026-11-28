import { IconEnum } from "/js/Modules/Shared/Domain/Enums/IconEnum.js";
import { LocaleEnum } from "/js/Modules/Shared/Domain/Enums/LocaleEnum.js";
import { DateTimer } from "/js/Modules/Shared/Infrastructure/Components/DateTimer.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";

import { MonitorsEventEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsEventEnum.js";
import { MonitorsFilterEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsFilterEnum.js";
import { MonitorsKeyEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsKeyEnum.js";
import { MonitorsTextEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsTextEnum.js";
import {
    INTERVAL_MONITOR_TYPES, METRIC_MONITOR_TYPES, MonitorDefaultEnum, MonitorListLimitEnum, MonitorTypeEnum, PERCENT_MONITOR_TYPES,
} from "/js/Modules/Monitors/Domain/Enums/MonitorTypeEnum.js";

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
// como se ven las listas de connections en la tabla y en el formulario
const LIST_JOINER = `${MonitorListLimitEnum.SEPARATOR} `;

/**
 * Tabla de "Monitores" del detalle de un proyecto: los recursos a vigilar (cpu, memoria, disco, gpu, red, carpetas,
 * patrones de log) con su monitor_uuid (primera columna), ambito, umbrales y ultimo valor por agente, y sus filtros
 * (en el front). "Editar" pide el modal (EDIT_MONITOR_REQUESTED: lo abre MonitorFormDialogView), activar / desactivar
 * manda el monitor entero (UPDATE_MONITOR_REQUESTED) y borrar pide un segundo clic en la propia fila. Tambien sabe
 * como se ve un monitor (config, unidad) y sus primitivos de formulario: el modal los usa. El refresco solo repinta la
 * tabla. Una sola instancia: guarda las referencias al DOM, el proyecto y los monitores pintados.
 */
export class MonitorsTableView {

    static #instance = null;

    #dateTimer;
    #dispatcher;
    #htmler;
    #textFormatter;
    #elements = {};
    #projectUuid = "";
    #monitorsByUuid = new Map();
    #pendingDeleteMonitorUuid = "";
    #filterTextTimeoutId = null;
    // los que cumplen los filtros (FilterMonitorsController): los que pinta la tabla
    #filteredMonitors = [];

    constructor() {
        this.#dateTimer = DateTimer.getInstance();
        this.#dispatcher = Dispatcher.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
    }

    /**
     * @returns {MonitorsTableView}
     */
    static getInstance() {
        MonitorsTableView.#instance ??= new MonitorsTableView();
        return MonitorsTableView.#instance;
    }

    init() {
        this.#elements = {
            pMonitorsMessage: document.getElementById("p-monitors-message"),
            pMonitorsErrors: document.getElementById("p-monitors-errors"),
            divMonitorsTable: document.getElementById("div-monitors-table"),
            formMonitorsFilters: document.getElementById("form-monitors-filters"),
            inputFilterMonitorText: document.getElementById("input-filter-monitor-text"),
            selectFilterMonitorScope: document.getElementById("select-filter-monitor-scope"),
            selectFilterMonitorType: document.getElementById("select-filter-monitor-type"),
            selectFilterMonitorEnabled: document.getElementById("select-filter-monitor-enabled"),
            buttonClearMonitorsFilters: document.getElementById("button-clear-monitors-filters"),
        };
        this.#elements.divMonitorsTable.addEventListener("click", (event) => this.#onTableClick(event));
        this.#elements.formMonitorsFilters.addEventListener("submit", (event) => event.preventDefault());
        this.#elements.inputFilterMonitorText.addEventListener("input", () => this.#onFilterTextInput());
        [this.#elements.selectFilterMonitorScope, this.#elements.selectFilterMonitorType, this.#elements.selectFilterMonitorEnabled]
            .forEach((select) => select.addEventListener("change", () => this.#dispatchFiltersChanged()));
        this.#elements.buttonClearMonitorsFilters.addEventListener("click", () => this.#onClearFiltersClick());
    }

    /**
     * El proyecto que se esta viendo. Al cambiar de proyecto, la tabla se vacia; en un refresco, no.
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
        this.renderMessage("");
        this.renderErrors([]);
    }

    /**
     * Los monitores del proyecto (para editar y llenar los filtros). La tabla la pinta renderFilteredMonitors
     * (FilterMonitorsController, justo despues).
     * @param {Object[]} monitors tal cual los devuelve la API (claves snake_case, con states[])
     */
    renderMonitors(monitors) {
        this.#monitorsByUuid = new Map(monitors.map((monitor) => [monitor[MonitorsKeyEnum.MONITOR_UUID], monitor]));
        if (!this.#monitorsByUuid.has(this.#pendingDeleteMonitorUuid)) {
            this.#pendingDeleteMonitorUuid = "";
        }
        this.renderErrors([]);
        this.#renderFilterOptions(monitors);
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
     * Como se ve la config de un monitor (en su fila y en el aviso de repetido del modal).
     * @param {Object} monitor tal cual lo devuelve la API
     * @returns {string}
     */
    getConfigLabel(monitor) {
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

    /**
     * Unidad de los umbrales de un tipo (en la tabla y en el modal).
     * @param {string} monitorType
     * @returns {string}
     */
    getUnit(monitorType) {
        return PERCENT_MONITOR_TYPES.includes(monitorType) ? UNIT_PERCENT : UNIT_MBIT;
    }

    /**
     * Un monitor de la API como los primitivos del formulario (los que entiende CreateMonitorDto / UpdateMonitorDto):
     * activar / desactivar desde la tabla y "Editar" (el modal).
     * @param {Object} monitor tal cual lo devuelve la API
     * @returns {Object}
     */
    getFormPrimitivesOfMonitor(monitor) {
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
            <td><strong>${h.getEscaped(monitor[MonitorsKeyEnum.MONITOR_NAME])}</strong><br><span class="muted mono">${h.getEscaped(this.getConfigLabel(monitor))}</span></td>
            <td class="mono">${h.getEscaped(monitor[MonitorsKeyEnum.MONITOR_TYPE])}</td>
            <td>${h.getBadge(monitor[MonitorsKeyEnum.IS_ENABLED] ? BADGE_ENABLED : BADGE_DISABLED)}</td>
            <td class="num nowrap">${h.getEscaped(hasInterval ? this.#textFormatter.getFormatted(MonitorsTextEnum.INTERVAL_SECONDS, monitor[MonitorsKeyEnum.INTERVAL_SECONDS]) : MonitorsTextEnum.EVERY_PASS)}</td>
            <td class="nowrap">${h.getEscaped(this.#getThresholdsLabel(monitor))}</td>
            <td>${this.#getStatesHtml(monitor[MonitorsKeyEnum.STATES] ?? [])}</td>
            <td class="row-actions is-compact">${this.#getActionsHtml(monitor)}</td>
        </tr>`;
    }

    #getThresholdsLabel(monitor) {
        if (!METRIC_MONITOR_TYPES.includes(monitor[MonitorsKeyEnum.MONITOR_TYPE])) return "—";
        const unit = this.getUnit(monitor[MonitorsKeyEnum.MONITOR_TYPE]);
        const hasWarning = monitor[MonitorsKeyEnum.WARNING_THRESHOLD] !== null && monitor[MonitorsKeyEnum.WARNING_THRESHOLD] !== undefined;
        const hasCritical = monitor[MonitorsKeyEnum.CRITICAL_THRESHOLD] !== null && monitor[MonitorsKeyEnum.CRITICAL_THRESHOLD] !== undefined;
        if (!hasWarning && !hasCritical) return MonitorsTextEnum.NO_THRESHOLD;
        return [
            hasWarning ? this.#textFormatter.getFormatted(MonitorsTextEnum.WARNING_THRESHOLD, monitor[MonitorsKeyEnum.WARNING_THRESHOLD], unit) : "",
            hasCritical ? this.#textFormatter.getFormatted(MonitorsTextEnum.CRITICAL_THRESHOLD, monitor[MonitorsKeyEnum.CRITICAL_THRESHOLD], unit) : "",
        ].filter(Boolean).join(" · ");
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
                if (monitor) this.#dispatcher.dispatch(MonitorsEventEnum.EDIT_MONITOR_REQUESTED, { monitor });
                return;
            case ACTION_TOGGLE:
                if (!monitor) return;
                this.#dispatcher.dispatch(MonitorsEventEnum.UPDATE_MONITOR_REQUESTED, {
                    ...this.getFormPrimitivesOfMonitor(monitor),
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

    #renderText(element, text) {
        element.textContent = text;
        element.classList.toggle(CSS_HIDDEN, text === "");
    }
}
