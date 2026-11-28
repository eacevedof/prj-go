import { DateTimer } from "/js/Modules/Shared/Infrastructure/Components/DateTimer.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";
import { NavigationView } from "/js/Modules/Shared/Infrastructure/Views/NavigationView.js";

import { AgentStatusEnum } from "/js/Modules/Agents/Domain/Enums/AgentStatusEnum.js";
import { AgentsEventEnum } from "/js/Modules/Agents/Domain/Enums/AgentsEventEnum.js";
import { AgentsKeyEnum } from "/js/Modules/Agents/Domain/Enums/AgentsKeyEnum.js";
import { AgentsTextEnum } from "/js/Modules/Agents/Domain/Enums/AgentsTextEnum.js";

const CSS_HIDDEN = "hidden";
// el filtro de texto espera a que se deje de escribir (como la tabla de agentes del proyecto)
const TEXT_FILTER_DEBOUNCE_MS = 300;

/**
 * Pantalla Agentes (#/agents): todos los agentes de todos los proyectos en una tabla de solo lectura (nombre, proyecto,
 * estado, host, cliente, ultimo latido y eventos de 24 h). Editar, borrar y crear monitores sigue en el detalle de su
 * proyecto: el nombre del proyecto y "Ver en su proyecto" llevan ahi. Filtros de texto y estado (html fijo: el
 * auto-refresco no pierde lo escrito). Una sola instancia: guarda las referencias al DOM.
 */
export class AgentsListView {

    static #instance = null;

    #dispatcher;
    #dateTimer;
    #htmler;
    #textFormatter;
    #navigationView;
    #elements = {};
    #textFilterTimeoutId = null;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#dateTimer = DateTimer.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#navigationView = NavigationView.getInstance();
    }

    /**
     * @returns {AgentsListView}
     */
    static getInstance() {
        AgentsListView.#instance ??= new AgentsListView();
        return AgentsListView.#instance;
    }

    init() {
        this.#elements = {
            spanAllAgentsCount: document.getElementById("span-all-agents-count"),
            formAllAgentsFilters: document.getElementById("form-all-agents-filters"),
            inputFilterAllAgentText: document.getElementById("input-filter-all-agent-text"),
            selectFilterAllAgentStatus: document.getElementById("select-filter-all-agent-status"),
            buttonClearAllAgentsFilters: document.getElementById("button-clear-all-agents-filters"),
            pAllAgentsErrors: document.getElementById("p-all-agents-errors"),
            pAllAgentsEmpty: document.getElementById("p-all-agents-empty"),
            divAllAgentsTable: document.getElementById("div-all-agents-table"),
        };
        const h = this.#htmler;
        this.#elements.selectFilterAllAgentStatus.innerHTML = `<option value="">${h.getEscaped(AgentsTextEnum.STATUS_ALL)}</option>`
            + AgentStatusEnum.VALUES.map((status) => `<option value="${h.getEscaped(status)}">${h.getEscaped(AgentsTextEnum.STATUS_LABELS[status])}</option>`).join("");
        this.#elements.formAllAgentsFilters.addEventListener("submit", (event) => this.#onFiltersSubmit(event));
        this.#elements.inputFilterAllAgentText.addEventListener("input", () => this.#onTextFilterInput());
        this.#elements.selectFilterAllAgentStatus.addEventListener("change", () => this.#dispatchFiltersChanged());
        this.#elements.buttonClearAllAgentsFilters.addEventListener("click", () => this.#onClearFiltersClick());
    }

    /**
     * @returns {{agentText: string, agentStatus: string}}
     */
    getFilters() {
        return {
            agentText: this.#elements.inputFilterAllAgentText.value,
            agentStatus: this.#elements.selectFilterAllAgentStatus.value,
        };
    }

    /**
     * @param {Object[]} filteredAgents los que cumplen los filtros (tal cual los da la API)
     * @param {number} agentsTotal todos, sin filtrar
     * @param {boolean} hasFilters
     * @param {string} serverNow UTC del servidor (para el "hace X")
     */
    renderAgents(filteredAgents, agentsTotal, hasFilters, serverNow) {
        this.#elements.spanAllAgentsCount.textContent = filteredAgents.length === agentsTotal
            ? this.#textFormatter.getFormatted(AgentsTextEnum.COUNT_ALL, agentsTotal)
            : this.#textFormatter.getFormatted(AgentsTextEnum.COUNT_FILTERED, filteredAgents.length, agentsTotal);
        this.#elements.pAllAgentsEmpty.textContent = hasFilters ? AgentsTextEnum.LIST_NO_MATCHES : AgentsTextEnum.ALL_LIST_EMPTY;
        this.#elements.pAllAgentsEmpty.classList.toggle(CSS_HIDDEN, filteredAgents.length > 0);
        this.#elements.divAllAgentsTable.classList.toggle(CSS_HIDDEN, filteredAgents.length === 0);
        this.#elements.divAllAgentsTable.innerHTML = filteredAgents.length === 0 ? "" : this.#getTableHtml(filteredAgents, serverNow);
    }

    /**
     * @param {string[]} errors
     */
    renderErrors(errors) {
        this.#elements.pAllAgentsErrors.textContent = errors.join(" · ");
        this.#elements.pAllAgentsErrors.classList.toggle(CSS_HIDDEN, errors.length === 0);
    }

    #getTableHtml(agents, serverNow) {
        const h = this.#htmler;
        return `<table class="table table-crud">
            <thead><tr>
                ${[AgentsTextEnum.COLUMN_AGENT, AgentsTextEnum.COLUMN_PROJECT, AgentsTextEnum.COLUMN_STATUS, AgentsTextEnum.COLUMN_HOST, AgentsTextEnum.COLUMN_CLIENT, AgentsTextEnum.COLUMN_LAST_SEEN]
                    .map((column) => `<th>${h.getEscaped(column)}</th>`).join("")}
                <th class="num">${h.getEscaped(AgentsTextEnum.COLUMN_ERRORS_24H)}</th><th class="num">${h.getEscaped(AgentsTextEnum.COLUMN_CRITICALS_24H)}</th><th class="row-actions is-compact">${h.getEscaped(AgentsTextEnum.COLUMN_ACTIONS)}</th>
            </tr></thead>
            <tbody>${agents.map((agent) => this.#getRowHtml(agent, serverNow)).join("")}</tbody>
        </table>`;
    }

    #getRowHtml(agent, serverNow) {
        const h = this.#htmler;
        const projectHash = this.#navigationView.getProjectDetailHash(String(agent[AgentsKeyEnum.PROJECT_UUID] ?? ""));
        const hostParts = [agent[AgentsKeyEnum.HOST_NAME], agent[AgentsKeyEnum.HOST_OS], agent[AgentsKeyEnum.HOST_IP]]
            .map((value) => String(value ?? "").trim()).filter(Boolean);
        const lastSeenAt = agent[AgentsKeyEnum.LAST_SEEN_AT];
        const isDisabled = agent[AgentsKeyEnum.IS_ENABLED] === false;
        return `<tr${isDisabled ? ` class="is-disabled"` : ""}>
            <td><span class="row-title">${h.getEscaped(agent[AgentsKeyEnum.AGENT_NAME])}</span><div class="row-sub"><code>${h.getEscaped(agent[AgentsKeyEnum.AGENT_UUID])}</code></div></td>
            <td><a href="${h.getEscaped(projectHash)}">${h.getEscaped(agent[AgentsKeyEnum.PROJECT_NAME])}</a></td>
            <td>${h.getBadge(agent[AgentsKeyEnum.AGENT_STATUS])}</td>
            <td>${hostParts.length ? h.getEscaped(hostParts.join(" · ")) : `<span class="muted">${h.getEscaped(AgentsTextEnum.HOST_UNKNOWN)}</span>`}</td>
            <td class="mono">${h.getEscaped(agent[AgentsKeyEnum.CLIENT_VERSION] ?? "")}</td>
            <td>${lastSeenAt
                ? `${h.getEscaped(this.#dateTimer.getUtcDateTime(lastSeenAt))}<br><span class="muted">${h.getEscaped(this.#dateTimer.getTimeAgo(lastSeenAt, serverNow))}</span>`
                : `<span class="muted">${h.getEscaped(AgentsTextEnum.NEVER_SEEN)}</span>`}</td>
            <td class="num">${h.getEscaped(agent[AgentsKeyEnum.ERRORS_24H] ?? 0)}</td>
            <td class="num">${h.getEscaped(agent[AgentsKeyEnum.CRITICALS_24H] ?? 0)}</td>
            <td class="row-actions is-compact"><a class="button button-small button-view" href="${h.getEscaped(projectHash)}">${h.getEscaped(AgentsTextEnum.OPEN_PROJECT)}</a></td>
        </tr>`;
    }

    #onFiltersSubmit(event) {
        event.preventDefault();
        clearTimeout(this.#textFilterTimeoutId);
        this.#dispatchFiltersChanged();
    }

    #onTextFilterInput() {
        clearTimeout(this.#textFilterTimeoutId);
        this.#textFilterTimeoutId = setTimeout(() => this.#dispatchFiltersChanged(), TEXT_FILTER_DEBOUNCE_MS);
    }

    #onClearFiltersClick() {
        clearTimeout(this.#textFilterTimeoutId);
        this.#elements.formAllAgentsFilters.reset();
        this.#dispatchFiltersChanged();
    }

    #dispatchFiltersChanged() {
        this.#dispatcher.dispatch(AgentsEventEnum.ALL_AGENTS_FILTERS_CHANGED, { filters: this.getFilters() });
    }
}
