import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";

import { EVENT_FACETS, EVENT_FILTER_FIELD_LABELS, EventFilterFieldEnum } from "/js/Modules/Events/Domain/Enums/EventFilterFieldEnum.js";
import { EventsFilterOptionKeyEnum } from "/js/Modules/Events/Domain/Enums/EventsFilterOptionKeyEnum.js";
import { EventsKeyEnum } from "/js/Modules/Events/Domain/Enums/EventsKeyEnum.js";
import { EventsMessageEnum } from "/js/Modules/Events/Domain/Enums/EventsMessageEnum.js";
import { EVENTS_REFRESH_LABELS, EVENTS_REFRESH_VALUES } from "/js/Modules/Events/Domain/Enums/EventsRefreshEnum.js";
import { EventsTextEnum } from "/js/Modules/Events/Domain/Enums/EventsTextEnum.js";
import { TIME_RANGE_LABELS, TIME_RANGE_SECONDS, TimeRangeEnum } from "/js/Modules/Events/Domain/Enums/TimeRangeEnum.js";
import { EventsFilterOptionsFilterer } from "/js/Modules/Events/Domain/Services/EventsFilterOptionsFilterer.js";
import { EventsQueryParser } from "/js/Modules/Events/Domain/Services/EventsQueryParser.js";
import { TimeRangeResolver } from "/js/Modules/Events/Domain/Services/TimeRangeResolver.js";

const CSS_HIDDEN = "hidden";
const CSS_IS_FILTERING = "is-filtering";
const ACTION_FILTER = "filter";
const ACTION_PILL_INVERT = "pill-invert";
const ACTION_PILL_REMOVE = "pill-remove";
const ACTION_PILLS_CLEAR = "pills-clear";
// contenedor de las casillas de un filtro multiple (dentro de su <details>)
const CSS_MULTI_SELECT_OPTIONS = "multi-select-options";

/**
 * Barra del visor de eventos tipo Discover: texto, rango de tiempo (atajos o a medida), auto-refresco, filtros
 * multiples Proyecto -> Agente -> Monitor y pastillas de filtro (incluir / excluir, invertibles). Es la dueña del estado
 * del hash: las otras vistas del visor (histograma, facetas, tabla) lo leen con getState y lo cambian con goToState, y
 * sus botones + / − (getFilterButtonsHtml) los atiende esta, en toda la seccion. Todo cambio es un cambio de hash: el
 * router vuelve a pedir la pantalla con el estado nuevo y la url se puede compartir. Los controles son html fijo; el
 * refresco solo repinta pastillas y desplegables. Una sola instancia: guarda las referencias al DOM, el estado y los
 * nombres ya vistos.
 */
export class EventsFiltersView {

    static #instance = null;

    #htmler;
    #textFormatter;
    #eventsFilterOptionsFilterer;
    #eventsQueryParser;
    #timeRangeResolver;
    #elements = {};
    #state = null;
    // uuid -> nombre de proyectos, agentes y monitores (catalogo, eventos y facetas): las pastillas enseñan el nombre
    #namesByUuid = new Map();
    // catalogo de los desplegables Proyecto / Agente / Monitor (GET /events/filter-options)
    #filterOptions = { projects: [], agents: [], monitors: [] };
    // html de cada desplegable ya pintado: un refresco con lo mismo no lo repinta (cerraria el desplegable abierto)
    #filterSelectHtmlById = new Map();

    constructor() {
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#eventsFilterOptionsFilterer = EventsFilterOptionsFilterer.getInstance();
        this.#eventsQueryParser = EventsQueryParser.getInstance();
        this.#timeRangeResolver = TimeRangeResolver.getInstance();
        this.#state = this.#eventsQueryParser.getState({});
    }

    /**
     * @returns {EventsFiltersView}
     */
    static getInstance() {
        EventsFiltersView.#instance ??= new EventsFiltersView();
        return EventsFiltersView.#instance;
    }

    init() {
        this.#elements = {
            sectionEvents: document.getElementById("section-events"),
            formEventsQuery: document.getElementById("form-events-query"),
            inputEventsSearch: document.getElementById("input-events-search"),
            selectEventsRange: document.getElementById("select-events-range"),
            formEventsCustomRange: document.getElementById("form-events-custom-range"),
            inputEventsFrom: document.getElementById("input-events-from"),
            inputEventsTo: document.getElementById("input-events-to"),
            pEventsRangeErrors: document.getElementById("p-events-range-errors"),
            selectEventsRefresh: document.getElementById("select-events-refresh"),
            detailsEventsProject: document.getElementById("details-events-project"),
            detailsEventsAgent: document.getElementById("details-events-agent"),
            detailsEventsMonitor: document.getElementById("details-events-monitor"),
            spanEventsRangeInfo: document.getElementById("span-events-range-info"),
            divEventsPills: document.getElementById("div-events-pills"),
        };
        this.#loadSelectOptions();
        this.#elements.formEventsQuery.addEventListener("submit", (event) => this.#onQuerySubmit(event));
        this.#elements.selectEventsRange.addEventListener("change", () => this.#onRangeChange());
        this.#elements.formEventsCustomRange.addEventListener("submit", (event) => this.#onCustomRangeSubmit(event));
        this.#elements.selectEventsRefresh.addEventListener("change", () => this.goToState(
            this.#eventsQueryParser.getStateWith(this.#state, { refresh: this.#elements.selectEventsRefresh.value })
        ));
        this.#elements.detailsEventsProject.addEventListener("change", () => this.#onProjectsChange());
        this.#elements.detailsEventsAgent.addEventListener("change", () => this.#onAgentsChange());
        this.#elements.detailsEventsMonitor.addEventListener("change", () => this.#onMonitorsChange());
        document.addEventListener("click", (event) => this.#onDocumentClick(event));
        // los + / − de facetas y tabla y los botones de las pastillas: en toda la seccion
        this.#elements.sectionEvents.addEventListener("click", (event) => this.#onClick(event));
    }

    /**
     * @returns {Object} el estado del hash pintado (ver EventsQueryParser)
     */
    getState() {
        return this.#state;
    }

    /**
     * Botones + / − de un valor (facetas y desplegado de un evento): los atiende esta vista.
     * @param {string} field
     * @param {string} value
     * @returns {string}
     */
    getFilterButtonsHtml(field, value) {
        const h = this.#htmler;
        const filterDataAttributes = `data-action="${ACTION_FILTER}" data-field="${h.getEscaped(field)}" data-value="${h.getEscaped(value)}"`;
        return `<span class="filter-buttons">
            <button type="button" class="filter-button" ${filterDataAttributes} data-excluded="0" aria-label="Incluir este valor" title="${h.getEscaped(EventsTextEnum.FILTER_INCLUDE_TITLE)}">+</button>
            <button type="button" class="filter-button" ${filterDataAttributes} data-excluded="1" aria-label="Excluir este valor" title="${h.getEscaped(EventsTextEnum.FILTER_EXCLUDE_TITLE)}">−</button>
        </span>`;
    }

    /**
     * El estado del hash en los controles (sin pisar lo que se este escribiendo) y las pastillas de filtro.
     * @param {Object} state ver EventsQueryParser
     * @param {{from: string, to: string}} fromTo el rango ya resuelto para esta peticion
     */
    renderState(state, fromTo) {
        // el texto del buscador solo se repone si no hay nada a medio escribir: ni con el foco dentro, ni con un texto
        // distinto del ultimo que se pinto (escrito y sin buscar todavia). Un refresco no puede pisar lo tecleado.
        const isSearchBeingEdited = document.activeElement === this.#elements.inputEventsSearch
            || this.#elements.inputEventsSearch.value !== (this.#state?.search ?? "");
        if (!isSearchBeingEdited || state.search !== (this.#state?.search ?? "")) {
            this.#elements.inputEventsSearch.value = state.search;
        }
        this.#state = state;
        this.#elements.selectEventsRange.value = state.range || TimeRangeEnum.CUSTOM;
        this.#elements.selectEventsRefresh.value = state.refresh;
        this.#elements.formEventsCustomRange.classList.toggle(CSS_HIDDEN, state.range !== "");
        if (state.range === "" && !this.#elements.formEventsCustomRange.contains(document.activeElement)) {
            this.#elements.inputEventsFrom.value = state.from;
            this.#elements.inputEventsTo.value = state.to;
        }
        this.#renderRangeErrors("");
        this.#elements.spanEventsRangeInfo.textContent = `${fromTo.from} → ${fromTo.to} UTC`;
        this.#renderFilterSelects();
        this.#renderPills();
    }

    /**
     * El catalogo de los desplegables Proyecto / Agente / Monitor. Tambien da nombre a los uuid de las pastillas.
     * @param {{projects: Object[], agents: Object[], monitors: Object[]}} filterOptions
     */
    renderFilterOptions(filterOptions) {
        this.#filterOptions = filterOptions;
        filterOptions.projects.forEach((project) => this.#namesByUuid.set(project[EventsFilterOptionKeyEnum.PROJECT_UUID], project[EventsFilterOptionKeyEnum.PROJECT_NAME]));
        filterOptions.agents.forEach((agent) => this.#namesByUuid.set(agent[EventsFilterOptionKeyEnum.AGENT_UUID], agent[EventsFilterOptionKeyEnum.AGENT_NAME]));
        filterOptions.monitors.forEach((monitor) => this.#namesByUuid.set(monitor[EventsFilterOptionKeyEnum.MONITOR_UUID], monitor[EventsFilterOptionKeyEnum.MONITOR_NAME]));
        this.#renderFilterSelects();
        this.#renderPills();
    }

    /**
     * Los nombres de proyecto y agente de una pagina de eventos: pueden mejorar una pastilla que salia con su uuid.
     * @param {Object[]} events
     */
    renderNamesOfEvents(events) {
        events.forEach((event) => {
            this.#namesByUuid.set(event[EventsKeyEnum.PROJECT_UUID], event[EventsKeyEnum.PROJECT_NAME]);
            this.#namesByUuid.set(event[EventsKeyEnum.AGENT_UUID], event[EventsKeyEnum.AGENT_NAME]);
        });
        this.#renderPills();
    }

    /**
     * Los nombres de las facetas de nombre (agent_name, project_name: su filter_value es el uuid).
     * @param {Object} facets {campo: [{value, filter_field, filter_value, count}]}
     */
    renderNamesOfFacets(facets) {
        EVENT_FACETS.filter((eventFacet) => eventFacet.isName).forEach((eventFacet) => {
            (facets[eventFacet.facet] ?? []).forEach((facetValue) => {
                if (facetValue.filter_value) this.#namesByUuid.set(String(facetValue.filter_value), String(facetValue.value ?? ""));
            });
        });
        this.#renderPills();
    }

    /**
     * Estado nuevo = hash nuevo. Mismo hash: no hay hashchange, se pide repintar igual.
     * @param {Object} state
     */
    goToState(state) {
        const nextHash = this.#eventsQueryParser.getHash(state);
        if (window.location.hash === nextHash) {
            window.dispatchEvent(new HashChangeEvent("hashchange"));
            return;
        }
        window.location.hash = nextHash;
    }

    #loadSelectOptions() {
        const rangeValues = [...Object.keys(TIME_RANGE_SECONDS), TimeRangeEnum.CUSTOM];
        this.#elements.selectEventsRange.innerHTML = rangeValues
            .map((range) => `<option value="${range}">${this.#htmler.getEscaped(TIME_RANGE_LABELS[range])}</option>`).join("");
        this.#elements.selectEventsRefresh.innerHTML = EVENTS_REFRESH_VALUES
            .map((refresh) => `<option value="${refresh}">${this.#htmler.getEscaped(EVENTS_REFRESH_LABELS[refresh])}</option>`).join("");
    }

    #renderPills() {
        const h = this.#htmler;
        const pills = this.#eventsQueryParser.getPills(this.#state);
        if (pills.length === 0) {
            this.#elements.divEventsPills.innerHTML = `<span class="muted">Sin filtros de campo. Añádelos con + / − en el panel de campos o al desplegar un evento.</span>`;
            return;
        }
        this.#elements.divEventsPills.innerHTML = pills.map((pill) => {
            const pillDataAttributes = `data-field="${h.getEscaped(pill.field)}" data-value="${h.getEscaped(pill.value)}" data-excluded="${pill.isExcluded ? "1" : "0"}"`;
            return `<span class="pill${pill.isExcluded ? " is-excluded" : ""}" title="${h.getEscaped(pill.field)}: ${h.getEscaped(pill.value)}">
                <span class="pill-text">${pill.isExcluded ? `<span class="pill-not">NO</span> ` : ""}${h.getEscaped(EVENT_FILTER_FIELD_LABELS[pill.field])}:
                    <strong>${h.getEscaped(this.#getDisplayValue(pill.field, pill.value))}</strong></span>
                <button type="button" class="pill-button" data-action="${ACTION_PILL_INVERT}" ${pillDataAttributes}
                    aria-label="Invertir el filtro" title="${pill.isExcluded ? "Pasar a incluir" : "Pasar a excluir"}">⇄</button>
                <button type="button" class="pill-button" data-action="${ACTION_PILL_REMOVE}" ${pillDataAttributes}
                    aria-label="Quitar el filtro" title="Quitar">×</button>
            </span>`;
        }).join("") + `<button type="button" class="button button-small button-ghost" data-action="${ACTION_PILLS_CLEAR}">Quitar todos</button>`;
    }

    // un uuid de proyecto, agente o monitor se enseña con su nombre si ya se ha visto
    #getDisplayValue(field, value) {
        const isUuidField = field === EventFilterFieldEnum.PROJECT_UUID || field === EventFilterFieldEnum.AGENT_UUID
            || field === EventFilterFieldEnum.MONITOR_UUID;
        return (isUuidField && this.#namesByUuid.get(value)) || value;
    }

    #renderFilterSelects() {
        const projectUuids = this.#getSelectedValues(EventFilterFieldEnum.PROJECT_UUID);
        const agentUuids = this.#getSelectedValues(EventFilterFieldEnum.AGENT_UUID);
        this.#renderMultiSelect(
            this.#elements.detailsEventsProject, EventFilterFieldEnum.PROJECT_UUID, EventsTextEnum.ALL_PROJECTS, EventsTextEnum.N_PROJECTS,
            this.#filterOptions.projects.map((project) => ({
                value: project[EventsFilterOptionKeyEnum.PROJECT_UUID],
                label: project[EventsFilterOptionKeyEnum.PROJECT_NAME],
            })),
        );
        this.#renderMultiSelect(
            this.#elements.detailsEventsAgent, EventFilterFieldEnum.AGENT_UUID, EventsTextEnum.ALL_AGENTS, EventsTextEnum.N_AGENTS,
            this.#eventsFilterOptionsFilterer.getAgentsOfProjects(this.#filterOptions.agents, projectUuids).map((agent) => ({
                value: agent[EventsFilterOptionKeyEnum.AGENT_UUID],
                label: agent[EventsFilterOptionKeyEnum.AGENT_NAME],
            })),
        );
        this.#renderMultiSelect(
            this.#elements.detailsEventsMonitor, EventFilterFieldEnum.MONITOR_UUID, EventsTextEnum.ALL_MONITORS, EventsTextEnum.N_MONITORS,
            this.#eventsFilterOptionsFilterer.getMonitorsOfProjectsAndAgents(
                this.#filterOptions.monitors, projectUuids, agentUuids, this.#filterOptions.agents
            ).map((monitor) => ({
                value: monitor[EventsFilterOptionKeyEnum.MONITOR_UUID],
                label: this.#getMonitorOptionLabel(monitor),
            })),
        );
    }

    /**
     * Un filtro multiple (<details> con casillas): el resumen dice que filtra ("Todos", el nombre o "3 agentes") y la
     * lista se repinta solo si cambia (un refresco con lo mismo no mueve lo que se esta marcando).
     * @param {HTMLDetailsElement} details
     * @param {string} field EventFilterFieldEnum
     * @param {string} allText sin nada marcado
     * @param {string} countText varios marcados ("{0} agentes")
     * @param {{value: string, label: string}[]} options
     */
    #renderMultiSelect(details, field, allText, countText, options) {
        const h = this.#htmler;
        const selectedValues = this.#getSelectedValues(field);
        // lo marcado sigue en la lista aunque ya no exista (borrado) o lo de arriba no lo ofrezca: se ve que filtra
        const missingOptions = selectedValues
            .filter((value) => !options.some((option) => option.value === value))
            .map((value) => ({ value, label: this.#namesByUuid.get(value) ?? value }));
        const listedOptions = [...options, ...missingOptions];
        const html = listedOptions.length === 0
            ? `<p class="muted">${h.getEscaped(EventsTextEnum.NO_OPTIONS)}</p>`
            : listedOptions.map((option) => `<label class="multi-select-option">
                <input type="checkbox" value="${h.getEscaped(option.value)}"${selectedValues.includes(option.value) ? " checked" : ""}>
                <span>${h.getEscaped(option.label)}</span></label>`).join("");
        const divOptions = details.querySelector(`.${CSS_MULTI_SELECT_OPTIONS}`);
        if (this.#filterSelectHtmlById.get(details.id) !== html) {
            this.#filterSelectHtmlById.set(details.id, html);
            divOptions.innerHTML = html;
        }
        divOptions.querySelectorAll("input[type=checkbox]").forEach((checkbox) => {
            checkbox.checked = selectedValues.includes(checkbox.value);
        });
        details.querySelector("summary").textContent = this.#getMultiSelectSummary(selectedValues, allText, countText);
        details.classList.toggle(CSS_IS_FILTERING, selectedValues.length > 0);
    }

    #getMultiSelectSummary(selectedValues, allText, countText) {
        if (selectedValues.length === 0) return allText;
        if (selectedValues.length === 1) return this.#namesByUuid.get(selectedValues[0]) ?? selectedValues[0];
        return this.#textFormatter.getFormatted(countText, selectedValues.length);
    }

    #getMonitorOptionLabel(monitor) {
        const textTemplate = monitor[EventsFilterOptionKeyEnum.AGENT_UUID] ? EventsTextEnum.MONITOR_OPTION : EventsTextEnum.MONITOR_OPTION_ALL_AGENTS;
        return this.#textFormatter.getFormatted(textTemplate, monitor[EventsFilterOptionKeyEnum.MONITOR_NAME], monitor[EventsFilterOptionKeyEnum.MONITOR_TYPE]);
    }

    /**
     * @param {string} field
     * @returns {string[]} los valores incluidos de ese campo
     */
    #getSelectedValues(field) {
        return this.#state.include[field] ?? [];
    }

    /**
     * @param {HTMLDetailsElement} details
     * @returns {string[]} las casillas marcadas ahora mismo
     */
    #getCheckedValues(details) {
        return [...details.querySelectorAll("input[type=checkbox]:checked")].map((checkbox) => checkbox.value);
    }

    // al cambiar los proyectos se desmarcan los agentes y monitores que ya no son de ninguno de ellos
    #onProjectsChange() {
        const projectUuids = this.#getCheckedValues(this.#elements.detailsEventsProject);
        const agentUuids = this.#eventsFilterOptionsFilterer.getUuidsInOptions(
            this.#getSelectedValues(EventFilterFieldEnum.AGENT_UUID),
            this.#eventsFilterOptionsFilterer.getAgentsOfProjects(this.#filterOptions.agents, projectUuids),
            EventsFilterOptionKeyEnum.AGENT_UUID,
        );
        this.goToState(this.#eventsQueryParser.getStateWithSelectedValues(this.#state, {
            [EventFilterFieldEnum.PROJECT_UUID]: projectUuids,
            [EventFilterFieldEnum.AGENT_UUID]: agentUuids,
            [EventFilterFieldEnum.MONITOR_UUID]: this.#getMonitorUuidsStillOffered(projectUuids, agentUuids),
        }));
    }

    // al cambiar los agentes se desmarcan los monitores que no aplican a ninguno
    #onAgentsChange() {
        const agentUuids = this.#getCheckedValues(this.#elements.detailsEventsAgent);
        this.goToState(this.#eventsQueryParser.getStateWithSelectedValues(this.#state, {
            [EventFilterFieldEnum.AGENT_UUID]: agentUuids,
            [EventFilterFieldEnum.MONITOR_UUID]: this.#getMonitorUuidsStillOffered(
                this.#getSelectedValues(EventFilterFieldEnum.PROJECT_UUID), agentUuids
            ),
        }));
    }

    #onMonitorsChange() {
        this.goToState(this.#eventsQueryParser.getStateWithSelectedValues(this.#state, {
            [EventFilterFieldEnum.MONITOR_UUID]: this.#getCheckedValues(this.#elements.detailsEventsMonitor),
        }));
    }

    #getMonitorUuidsStillOffered(projectUuids, agentUuids) {
        return this.#eventsFilterOptionsFilterer.getUuidsInOptions(
            this.#getSelectedValues(EventFilterFieldEnum.MONITOR_UUID),
            this.#eventsFilterOptionsFilterer.getMonitorsOfProjectsAndAgents(
                this.#filterOptions.monitors, projectUuids, agentUuids, this.#filterOptions.agents
            ),
            EventsFilterOptionKeyEnum.MONITOR_UUID,
        );
    }

    // un filtro multiple abierto se cierra al hacer clic fuera (o al abrir otro)
    #onDocumentClick(event) {
        [this.#elements.detailsEventsProject, this.#elements.detailsEventsAgent, this.#elements.detailsEventsMonitor]
            .filter((details) => details.open && !details.contains(event.target))
            .forEach((details) => details.removeAttribute("open"));
    }

    #onClick(event) {
        const target = event.target.closest("[data-action]");
        if (!target) return;
        const dataset = target.dataset;
        const isExcluded = dataset.excluded === "1";
        switch (dataset.action) {
            case ACTION_FILTER:
                this.goToState(isExcluded
                    ? this.#eventsQueryParser.getStateWithExcludedFilter(this.#state, dataset.field, dataset.value)
                    : this.#eventsQueryParser.getStateWithIncludedFilter(this.#state, dataset.field, dataset.value));
                return;
            case ACTION_PILL_INVERT:
                this.goToState(isExcluded
                    ? this.#eventsQueryParser.getStateWithIncludedFilter(this.#state, dataset.field, dataset.value)
                    : this.#eventsQueryParser.getStateWithExcludedFilter(this.#state, dataset.field, dataset.value));
                return;
            case ACTION_PILL_REMOVE:
                this.goToState(this.#eventsQueryParser.getStateWithoutFilter(this.#state, dataset.field, dataset.value));
                return;
            case ACTION_PILLS_CLEAR:
                this.goToState(this.#eventsQueryParser.getStateWithoutFilters(this.#state));
                return;
            default:
        }
    }

    #onQuerySubmit(event) {
        event.preventDefault();
        this.goToState(this.#eventsQueryParser.getStateWith(this.#state, { search: this.#elements.inputEventsSearch.value.trim() }));
    }

    #onRangeChange() {
        const range = this.#elements.selectEventsRange.value;
        if (range !== TimeRangeEnum.CUSTOM) {
            this.goToState(this.#eventsQueryParser.getStateWith(this.#state, { range, from: "", to: "" }));
            return;
        }
        // a medida: se enseñan los dos campos con el rango que se estaba viendo, y se aplica al enviarlos
        const fromTo = this.#timeRangeResolver.getFromTo(this.#state, new Date());
        this.#elements.inputEventsFrom.value = fromTo.from;
        this.#elements.inputEventsTo.value = fromTo.to;
        this.#elements.formEventsCustomRange.classList.remove(CSS_HIDDEN);
        this.#elements.inputEventsFrom.focus();
    }

    #onCustomRangeSubmit(event) {
        event.preventDefault();
        const from = this.#elements.inputEventsFrom.value.trim();
        const to = this.#elements.inputEventsTo.value.trim();
        if (!this.#eventsQueryParser.isUtcDateTime(from) || !this.#eventsQueryParser.isUtcDateTime(to) || from > to) {
            this.#renderRangeErrors(EventsMessageEnum.FROM_TO_IS_NOT_VALID);
            return;
        }
        this.goToState(this.#eventsQueryParser.getStateWith(this.#state, { range: "", from, to }));
    }

    #renderRangeErrors(text) {
        this.#elements.pEventsRangeErrors.textContent = text;
        this.#elements.pEventsRangeErrors.classList.toggle(CSS_HIDDEN, text === "");
    }
}
