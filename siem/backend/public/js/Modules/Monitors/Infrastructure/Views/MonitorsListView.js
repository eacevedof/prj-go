import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";
import { NavigationView } from "/js/Modules/Shared/Infrastructure/Views/NavigationView.js";

import { INTERVAL_MONITOR_TYPES, MONITOR_TYPE_LABELS, MONITOR_TYPES } from "/js/Modules/Monitors/Domain/Enums/MonitorTypeEnum.js";
import { MonitorsEventEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsEventEnum.js";
import { MonitorsFilterEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsFilterEnum.js";
import { MonitorsKeyEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsKeyEnum.js";
import { MonitorsTextEnum } from "/js/Modules/Monitors/Domain/Enums/MonitorsTextEnum.js";

const CSS_HIDDEN = "hidden";

/**
 * Pantalla Monitores (#/monitors): todos los monitores de todos los proyectos en una tabla de solo lectura (nombre,
 * proyecto, ambito, tipo, activo, cada). Crear, editar y borrar sigue en el detalle de su proyecto: el nombre del
 * proyecto y "Ver en su proyecto" llevan ahi. Filtros de texto, tipo y activo (html fijo: el auto-refresco no pierde lo
 * escrito). Una sola instancia: guarda las referencias al DOM.
 */
export class MonitorsListView {

    static #instance = null;

    #dispatcher;
    #htmler;
    #textFormatter;
    #navigationView;
    #elements = {};

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#navigationView = NavigationView.getInstance();
    }

    /**
     * @returns {MonitorsListView}
     */
    static getInstance() {
        MonitorsListView.#instance ??= new MonitorsListView();
        return MonitorsListView.#instance;
    }

    init() {
        this.#elements = {
            spanAllMonitorsCount: document.getElementById("span-all-monitors-count"),
            formAllMonitorsFilters: document.getElementById("form-all-monitors-filters"),
            inputFilterAllMonitorText: document.getElementById("input-filter-all-monitor-text"),
            selectFilterAllMonitorType: document.getElementById("select-filter-all-monitor-type"),
            selectFilterAllMonitorEnabled: document.getElementById("select-filter-all-monitor-enabled"),
            buttonClearAllMonitorsFilters: document.getElementById("button-clear-all-monitors-filters"),
            pAllMonitorsErrors: document.getElementById("p-all-monitors-errors"),
            pAllMonitorsEmpty: document.getElementById("p-all-monitors-empty"),
            divAllMonitorsTable: document.getElementById("div-all-monitors-table"),
        };
        const h = this.#htmler;
        this.#elements.selectFilterAllMonitorType.innerHTML = `<option value="">${h.getEscaped(MonitorsTextEnum.FILTER_TYPE_ANY)}</option>`
            + MONITOR_TYPES.map((monitorType) => `<option value="${h.getEscaped(monitorType)}">${h.getEscaped(MONITOR_TYPE_LABELS[monitorType] ?? monitorType)}</option>`).join("");
        this.#elements.selectFilterAllMonitorEnabled.innerHTML = [
            ["", MonitorsTextEnum.FILTER_ENABLED_ANY],
            [MonitorsFilterEnum.ENABLED_YES, MonitorsTextEnum.FILTER_ENABLED_YES],
            [MonitorsFilterEnum.ENABLED_NO, MonitorsTextEnum.FILTER_ENABLED_NO],
        ].map(([value, label]) => `<option value="${h.getEscaped(value)}">${h.getEscaped(label)}</option>`).join("");
        this.#elements.formAllMonitorsFilters.addEventListener("submit", (event) => event.preventDefault());
        this.#elements.inputFilterAllMonitorText.addEventListener("input", () => this.#dispatchFiltersChanged());
        this.#elements.selectFilterAllMonitorType.addEventListener("change", () => this.#dispatchFiltersChanged());
        this.#elements.selectFilterAllMonitorEnabled.addEventListener("change", () => this.#dispatchFiltersChanged());
        this.#elements.buttonClearAllMonitorsFilters.addEventListener("click", () => {
            this.#elements.formAllMonitorsFilters.reset();
            this.#dispatchFiltersChanged();
        });
    }

    /**
     * @returns {{monitorText: string, monitorType: string, monitorEnabled: string}}
     */
    getFilters() {
        return {
            monitorText: this.#elements.inputFilterAllMonitorText.value,
            monitorType: this.#elements.selectFilterAllMonitorType.value,
            monitorEnabled: this.#elements.selectFilterAllMonitorEnabled.value,
        };
    }

    /**
     * @param {Object[]} filteredMonitors los que cumplen los filtros (tal cual los da la API)
     * @param {number} monitorsTotal todos, sin filtrar
     * @param {boolean} hasFilters
     */
    renderMonitors(filteredMonitors, monitorsTotal, hasFilters) {
        this.#elements.spanAllMonitorsCount.textContent = filteredMonitors.length === monitorsTotal
            ? this.#textFormatter.getFormatted(MonitorsTextEnum.COUNT_ALL, monitorsTotal)
            : this.#textFormatter.getFormatted(MonitorsTextEnum.COUNT_FILTERED, filteredMonitors.length, monitorsTotal);
        this.#elements.pAllMonitorsEmpty.textContent = hasFilters ? MonitorsTextEnum.FILTER_NO_MATCHES : MonitorsTextEnum.ALL_LIST_EMPTY;
        this.#elements.pAllMonitorsEmpty.classList.toggle(CSS_HIDDEN, filteredMonitors.length > 0);
        this.#elements.divAllMonitorsTable.classList.toggle(CSS_HIDDEN, filteredMonitors.length === 0);
        this.#elements.divAllMonitorsTable.innerHTML = filteredMonitors.length === 0 ? "" : this.#getTableHtml(filteredMonitors);
    }

    /**
     * @param {string[]} errors
     */
    renderErrors(errors) {
        this.#elements.pAllMonitorsErrors.textContent = errors.join(" · ");
        this.#elements.pAllMonitorsErrors.classList.toggle(CSS_HIDDEN, errors.length === 0);
    }

    #getTableHtml(monitors) {
        const h = this.#htmler;
        return `<table class="table table-crud">
            <thead><tr>
                ${[MonitorsTextEnum.COLUMN_MONITOR, MonitorsTextEnum.COLUMN_PROJECT, MonitorsTextEnum.COLUMN_SCOPE, MonitorsTextEnum.COLUMN_TYPE, MonitorsTextEnum.COLUMN_ENABLED]
                    .map((column) => `<th>${h.getEscaped(column)}</th>`).join("")}<th class="num">${h.getEscaped(MonitorsTextEnum.COLUMN_INTERVAL)}</th>
                <th class="row-actions is-compact">${h.getEscaped(MonitorsTextEnum.COLUMN_ACTIONS)}</th>
            </tr></thead>
            <tbody>${monitors.map((monitor) => this.#getRowHtml(monitor)).join("")}</tbody>
        </table>`;
    }

    #getRowHtml(monitor) {
        const h = this.#htmler;
        const projectHash = this.#navigationView.getProjectDetailHash(String(monitor[MonitorsKeyEnum.PROJECT_UUID] ?? ""));
        const monitorType = String(monitor[MonitorsKeyEnum.MONITOR_TYPE] ?? "");
        const isEnabled = monitor[MonitorsKeyEnum.IS_ENABLED] !== false;
        const scope = monitor[MonitorsKeyEnum.AGENT_UUID]
            ? (monitor[MonitorsKeyEnum.AGENT_NAME] || monitor[MonitorsKeyEnum.AGENT_UUID])
            : MonitorsTextEnum.ALL_AGENTS;
        const interval = INTERVAL_MONITOR_TYPES.includes(monitorType)
            ? this.#textFormatter.getFormatted(MonitorsTextEnum.INTERVAL_SECONDS, monitor[MonitorsKeyEnum.INTERVAL_SECONDS] ?? "")
            : MonitorsTextEnum.EVERY_PASS;
        return `<tr${isEnabled ? "" : ` class="is-disabled"`}>
            <td><span class="row-title">${h.getEscaped(monitor[MonitorsKeyEnum.MONITOR_NAME])}</span><div class="row-sub"><code>${h.getEscaped(monitor[MonitorsKeyEnum.MONITOR_UUID])}</code></div></td>
            <td><a href="${h.getEscaped(projectHash)}">${h.getEscaped(monitor[MonitorsKeyEnum.PROJECT_NAME])}</a></td>
            <td>${h.getEscaped(scope)}</td>
            <td>${h.getEscaped(MONITOR_TYPE_LABELS[monitorType] ?? monitorType)}</td>
            <td>${h.getEscaped(isEnabled ? MonitorsTextEnum.ENABLED_YES : MonitorsTextEnum.ENABLED_NO)}</td>
            <td class="num nowrap">${h.getEscaped(interval)}</td>
            <td class="row-actions is-compact"><a class="button button-small button-view" href="${h.getEscaped(projectHash)}">${h.getEscaped(MonitorsTextEnum.OPEN_PROJECT)}</a></td>
        </tr>`;
    }

    #dispatchFiltersChanged() {
        this.#dispatcher.dispatch(MonitorsEventEnum.ALL_MONITORS_FILTERS_CHANGED, { filters: this.getFilters() });
    }
}
