import { DateTimer } from "/js/Modules/Shared/Infrastructure/Components/DateTimer.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { NumberFormatter } from "/js/Modules/Shared/Infrastructure/Components/NumberFormatter.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";

import {
    EVENT_FACETS, EVENT_FILTER_FIELD_LABELS, EVENT_FILTER_FIELDS, EventFilterFieldEnum,
} from "/js/Modules/Events/Domain/Enums/EventFilterFieldEnum.js";
import { EventSeverityEnum } from "/js/Modules/Events/Domain/Enums/EventSeverityEnum.js";
import { EventsFilterOptionKeyEnum } from "/js/Modules/Events/Domain/Enums/EventsFilterOptionKeyEnum.js";
import { EventsKeyEnum } from "/js/Modules/Events/Domain/Enums/EventsKeyEnum.js";
import { EventsMessageEnum } from "/js/Modules/Events/Domain/Enums/EventsMessageEnum.js";
import { EventsPaginationEnum } from "/js/Modules/Events/Domain/Enums/EventsPaginationEnum.js";
import { EVENTS_REFRESH_LABELS, EVENTS_REFRESH_VALUES } from "/js/Modules/Events/Domain/Enums/EventsRefreshEnum.js";
import { EventsTextEnum } from "/js/Modules/Events/Domain/Enums/EventsTextEnum.js";
import { TIME_RANGE_LABELS, TIME_RANGE_SECONDS, TimeRangeEnum } from "/js/Modules/Events/Domain/Enums/TimeRangeEnum.js";
import { EventFieldsReader } from "/js/Modules/Events/Domain/Services/EventFieldsReader.js";
import { EventsFilterOptionsFilterer } from "/js/Modules/Events/Domain/Services/EventsFilterOptionsFilterer.js";
import { EventsQueryParser } from "/js/Modules/Events/Domain/Services/EventsQueryParser.js";
import { HistogramScaler } from "/js/Modules/Events/Domain/Services/HistogramScaler.js";
import { TimeRangeResolver } from "/js/Modules/Events/Domain/Services/TimeRangeResolver.js";

const CSS_HIDDEN = "hidden";
const CSS_IS_FILTERING = "is-filtering";
const CSS_IS_LOADING = "is-loading";
const ACTION_FILTER = "filter";
const ACTION_PILL_INVERT = "pill-invert";
const ACTION_PILL_REMOVE = "pill-remove";
const ACTION_PILLS_CLEAR = "pills-clear";
const ACTION_ROW_TOGGLE = "row-toggle";
const ACTION_BUCKET = "bucket";
const ACTION_COLUMN_TOGGLE = "column-toggle";
const ACTION_COLUMN_MOVE = "column-move";
const ACTION_COLUMNS_RESET = "columns-reset";
// EventSeverityEnum va de menos a mas grave: la leyenda, de mas a menos
const SEVERITIES_TOP_DOWN = Object.freeze(Object.values(EventSeverityEnum).reverse());
const HISTOGRAM_BOX = Object.freeze({ width: 960, height: 170, left: 40, right: 8, top: 10, bottom: 24 });
// etiquetas de los ejes: hueco entre el eje Y y su numero, ajuste vertical para centrarlo en su linea y altura del
// texto del eje X sobre el borde inferior
const Y_AXIS_LABEL_GAP = 6;
const Y_AXIS_LABEL_SHIFT = 3.5;
const X_AXIS_LABEL_BOTTOM = 7;
// barra de un valor de faceta: en % del mas repetido, con un minimo para que se vea
const FACET_BAR_MIN_PERCENT = 2;
const PERCENT = 100;
// columnas de siempre (#, fecha, gravedad, proyecto / agente, fuente, mensaje); con columnas elegidas: #, fecha y las elegidas
const DEFAULT_TABLE_COLUMNS = 6;
const FIXED_TABLE_COLUMNS = 2;
// contenedor de las casillas de un filtro multiple (dentro de su <details>)
const CSS_MULTI_SELECT_OPTIONS = "multi-select-options";
// rel de los enlaces del paginador
const PAGER_REL_PREVIOUS = "prev";
const PAGER_REL_NEXT = "next";

/**
 * Visor de eventos tipo Discover: barra de texto, rango de tiempo (atajos o a medida), auto-refresco, pastillas de
 * filtro (incluir / excluir, invertibles), histograma apilado por gravedad, panel lateral de campos con sus valores
 * mas repetidos, y tabla con filas desplegables (todos los campos del evento y sus attributes). Todo cambio es un
 * cambio de hash: el router vuelve a pedir la pantalla con el estado nuevo y la url se puede compartir.
 * Los controles son html fijo; el refresco solo repinta pastillas, histograma, facetas y tabla, y respeta las filas
 * desplegadas. Una sola instancia: guarda las referencias al DOM y lo ultimo pintado.
 */
export class EventsView {

    static #instance = null;

    #dateTimer;
    #htmler;
    #numberFormatter;
    #textFormatter;
    #eventFieldsReader;
    #eventsFilterOptionsFilterer;
    #eventsQueryParser;
    #histogramScaler;
    #timeRangeResolver;
    #elements = {};
    #state = null;
    #eventsPage = null;
    #facets = null;
    #bucketSeconds = 0;
    #expandedEventIds = new Set();
    // uuid -> nombre de proyectos, agentes y monitores (catalogo, eventos y facetas): las pastillas enseñan el nombre
    #namesByUuid = new Map();
    // catalogo de los desplegables Proyecto / Agente / Monitor (GET /events/filter-options)
    #filterOptions = { projects: [], agents: [], monitors: [] };
    // html de cada desplegable ya pintado: un refresco con lo mismo no lo repinta (cerraria el desplegable abierto)
    #filterSelectHtmlById = new Map();

    constructor() {
        this.#dateTimer = DateTimer.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#numberFormatter = NumberFormatter.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#eventFieldsReader = EventFieldsReader.getInstance();
        this.#eventsFilterOptionsFilterer = EventsFilterOptionsFilterer.getInstance();
        this.#eventsQueryParser = EventsQueryParser.getInstance();
        this.#histogramScaler = HistogramScaler.getInstance();
        this.#timeRangeResolver = TimeRangeResolver.getInstance();
        this.#state = this.#eventsQueryParser.getState({});
    }

    /**
     * @returns {EventsView}
     */
    static getInstance() {
        EventsView.#instance ??= new EventsView();
        return EventsView.#instance;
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
            divEventsHistogram: document.getElementById("div-events-histogram"),
            pEventsHistogramInfo: document.getElementById("p-events-histogram-info"),
            divEventsFacets: document.getElementById("div-events-facets"),
            pEventsErrors: document.getElementById("p-events-errors"),
            divEventsTable: document.getElementById("div-events-table"),
            navEventsPagerTop: document.getElementById("nav-events-pager-top"),
            navEventsPagerBottom: document.getElementById("nav-events-pager-bottom"),
        };
        this.#loadSelectOptions();
        this.#elements.formEventsQuery.addEventListener("submit", (event) => this.#onQuerySubmit(event));
        this.#elements.selectEventsRange.addEventListener("change", () => this.#onRangeChange());
        this.#elements.formEventsCustomRange.addEventListener("submit", (event) => this.#onCustomRangeSubmit(event));
        this.#elements.selectEventsRefresh.addEventListener("change", () => this.#goToState(
            this.#eventsQueryParser.getStateWith(this.#state, { refresh: this.#elements.selectEventsRefresh.value })
        ));
        this.#elements.detailsEventsProject.addEventListener("change", () => this.#onProjectsChange());
        this.#elements.detailsEventsAgent.addEventListener("change", () => this.#onAgentsChange());
        this.#elements.detailsEventsMonitor.addEventListener("change", () => this.#onMonitorsChange());
        document.addEventListener("click", (event) => this.#onDocumentClick(event));
        this.#elements.sectionEvents.addEventListener("click", (event) => this.#onClick(event));
        this.#elements.divEventsHistogram.addEventListener("mouseover", (event) => this.#onHistogramHover(event));
        this.#elements.divEventsHistogram.addEventListener("focusin", (event) => this.#onHistogramHover(event));
        this.#elements.divEventsHistogram.addEventListener("mouseleave", () => this.#renderHistogramInfo(EventsTextEnum.HISTOGRAM_HINT));
        this.#elements.divEventsHistogram.addEventListener("keydown", (event) => this.#onHistogramKeydown(event));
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
     * @param {{events: Object[], page: number, pageSize: number, hasMore: boolean}} eventsPage
     */
    renderEvents(eventsPage) {
        const previousPage = this.#eventsPage?.page;
        this.#eventsPage = eventsPage;
        eventsPage.events.forEach((event) => {
            this.#namesByUuid.set(event[EventsKeyEnum.PROJECT_UUID], event[EventsKeyEnum.PROJECT_NAME]);
            this.#namesByUuid.set(event[EventsKeyEnum.AGENT_UUID], event[EventsKeyEnum.AGENT_NAME]);
        });
        // una fila desplegada que ya no esta en la pagina no se queda en memoria
        const eventIds = new Set(eventsPage.events.map((event) => String(event[EventsKeyEnum.EVENT_ID])));
        this.#expandedEventIds = new Set([...this.#expandedEventIds].filter((eventId) => eventIds.has(eventId)));

        this.renderErrors([]);
        this.renderLoaded();
        this.#renderTable();
        this.#renderPager();
        // pagina nueva pedida desde el paginador de abajo: se sube a su principio (el de arriba ya esta a la vista)
        const isTopPagerAbove = this.#elements.navEventsPagerTop.getBoundingClientRect().top < 0;
        if (previousPage !== undefined && previousPage !== eventsPage.page && isTopPagerAbove) {
            this.#elements.navEventsPagerTop.scrollIntoView({ block: "start" });
        }
        // los nombres recien aprendidos pueden mejorar una pastilla que salia con su uuid
        this.#renderPills();
    }

    /**
     * @param {string[]} errors de la tabla de eventos
     */
    renderErrors(errors) {
        this.#elements.pEventsErrors.textContent = errors.join(" · ");
        this.#elements.pEventsErrors.classList.toggle(CSS_HIDDEN, errors.length === 0);
        if (errors.length) {
            this.#eventsPage = null;
            this.renderLoaded();
            this.#elements.divEventsTable.innerHTML = "";
            this.#renderPager();
        }
    }

    /**
     * Velo de carga sobre el listado mientras llega otra pagina u otra consulta: la tabla vieja se queda atenuada debajo
     * (no salta la pagina) y el paginador dice "cargando…". El auto-refresco no lo usa: parpadearia cada pocos segundos.
     */
    renderLoading() {
        this.#getLoadingElements().forEach((element) => element.classList.add(CSS_IS_LOADING));
        this.#elements.divEventsTable.setAttribute("aria-busy", "true");
    }

    /**
     * Quita el velo de carga: llego la respuesta (o un error).
     */
    renderLoaded() {
        this.#getLoadingElements().forEach((element) => element.classList.remove(CSS_IS_LOADING));
        this.#elements.divEventsTable.setAttribute("aria-busy", "false");
    }

    // los que llevan el velo de carga: el listado y los dos paginadores
    #getLoadingElements() {
        return [this.#elements.divEventsTable, this.#elements.navEventsPagerTop, this.#elements.navEventsPagerBottom];
    }

    /**
     * @param {{bucketSeconds: number, buckets: Object[]}} histogram
     */
    renderHistogram(histogram) {
        this.#bucketSeconds = histogram.bucketSeconds;
        this.#elements.divEventsHistogram.innerHTML = this.#getHistogramHtml(histogram);
        this.#renderHistogramInfo(EventsTextEnum.HISTOGRAM_HINT);
    }

    /**
     * @param {string[]} errors
     */
    renderHistogramErrors(errors) {
        this.#elements.divEventsHistogram.innerHTML = `<p class="error">Histograma: ${this.#htmler.getEscaped(errors.join(" · "))}</p>`;
        this.#renderHistogramInfo("");
    }

    /**
     * @param {Object} facets {campo: [{value, filter_field, filter_value, count}]}
     */
    renderFacets(facets) {
        this.#facets = facets;
        EVENT_FACETS.filter((eventFacet) => eventFacet.isName).forEach((eventFacet) => {
            (facets[eventFacet.facet] ?? []).forEach((item) => {
                if (item.filter_value) this.#namesByUuid.set(String(item.filter_value), String(item.value ?? ""));
            });
        });
        this.#renderFacetsList();
        this.#renderPills();
    }

    /**
     * @param {string[]} errors
     */
    renderFacetsErrors(errors) {
        this.#facets = null;
        this.#elements.divEventsFacets.innerHTML = `<p class="error">Campos: ${this.#htmler.getEscaped(errors.join(" · "))}</p>`;
    }

    #loadSelectOptions() {
        const rangeValues = [...Object.keys(TIME_RANGE_SECONDS), TimeRangeEnum.CUSTOM];
        this.#elements.selectEventsRange.innerHTML = rangeValues
            .map((range) => `<option value="${range}">${this.#htmler.getEscaped(TIME_RANGE_LABELS[range])}</option>`).join("");
        this.#elements.selectEventsRefresh.innerHTML = EVENTS_REFRESH_VALUES
            .map((refresh) => `<option value="${refresh}">${this.#htmler.getEscaped(EVENTS_REFRESH_LABELS[refresh])}</option>`).join("");
    }

    // ---- pastillas ----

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

    // ---- filtros multiples Proyecto -> Agente -> Monitor ----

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
        this.#goToState(this.#eventsQueryParser.getStateWithSelectedValues(this.#state, {
            [EventFilterFieldEnum.PROJECT_UUID]: projectUuids,
            [EventFilterFieldEnum.AGENT_UUID]: agentUuids,
            [EventFilterFieldEnum.MONITOR_UUID]: this.#getMonitorUuidsStillOffered(projectUuids, agentUuids),
        }));
    }

    // al cambiar los agentes se desmarcan los monitores que no aplican a ninguno
    #onAgentsChange() {
        const agentUuids = this.#getCheckedValues(this.#elements.detailsEventsAgent);
        this.#goToState(this.#eventsQueryParser.getStateWithSelectedValues(this.#state, {
            [EventFilterFieldEnum.AGENT_UUID]: agentUuids,
            [EventFilterFieldEnum.MONITOR_UUID]: this.#getMonitorUuidsStillOffered(
                this.#getSelectedValues(EventFilterFieldEnum.PROJECT_UUID), agentUuids
            ),
        }));
    }

    #onMonitorsChange() {
        this.#goToState(this.#eventsQueryParser.getStateWithSelectedValues(this.#state, {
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

    // ---- histograma ----

    #getHistogramHtml(histogram) {
        const h = this.#htmler;
        const chart = this.#histogramScaler.getChart(histogram.buckets, histogram.bucketSeconds, HISTOGRAM_BOX);
        if (chart.bars.length === 0) {
            return `<p class="empty">Sin datos para el histograma en este rango.</p>`;
        }
        const baselineY = chart.plot.y + chart.plot.height;
        const gridHtml = chart.yTicks.map((tick) => `
            <line class="chart-grid" x1="${chart.plot.x}" x2="${chart.plot.x + chart.plot.width}" y1="${tick.y.toFixed(1)}" y2="${tick.y.toFixed(1)}"></line>
            <text class="chart-axis" x="${chart.plot.x - Y_AXIS_LABEL_GAP}" y="${(tick.y + Y_AXIS_LABEL_SHIFT).toFixed(1)}" text-anchor="end">${h.getEscaped(tick.label)}</text>`).join("");
        const barsHtml = chart.bars.map((bar) => {
            const fromTo = this.#timeRangeResolver.getBucketFromTo(bar.bucketAt, histogram.bucketSeconds);
            const bucketInfo = this.#getBucketInfo(bar, fromTo);
            return `<g class="chart-bar" tabindex="0" role="button" data-action="${ACTION_BUCKET}"
                    data-from="${h.getEscaped(fromTo.from)}" data-to="${h.getEscaped(fromTo.to)}" data-info="${h.getEscaped(bucketInfo)}">
                <title>${h.getEscaped(bucketInfo)}</title>
                <rect class="chart-hit" x="${bar.slotX.toFixed(2)}" y="${chart.plot.y}" width="${bar.slotWidth.toFixed(2)}" height="${chart.plot.height}"></rect>
                ${bar.segments.map((segment) => `<rect class="chart-segment severity-${segment.severity}" x="${bar.x.toFixed(2)}"
                    y="${segment.y.toFixed(2)}" width="${bar.width.toFixed(2)}" height="${segment.height.toFixed(2)}"></rect>`).join("")}
            </g>`;
        }).join("");
        const xTicksHtml = chart.xTicks.map((tick) => `
            <text class="chart-axis" x="${tick.x.toFixed(1)}" y="${HISTOGRAM_BOX.height - X_AXIS_LABEL_BOTTOM}" text-anchor="middle">${h.getEscaped(tick.label)}</text>`).join("");

        return `<svg class="chart" viewBox="0 0 ${HISTOGRAM_BOX.width} ${HISTOGRAM_BOX.height}" role="img"
                aria-label="Eventos por tramo de tiempo, apilados por gravedad: ${this.#numberFormatter.getNumber(chart.total)} en el rango">
            ${gridHtml}
            <line class="chart-baseline" x1="${chart.plot.x}" x2="${chart.plot.x + chart.plot.width}" y1="${baselineY}" y2="${baselineY}"></line>
            ${barsHtml}
            ${xTicksHtml}
        </svg>
        <div class="chart-legend">
            <span class="muted">${this.#numberFormatter.getNumber(chart.total)} eventos · tramos de ${h.getEscaped(this.#dateTimer.getDuration(histogram.bucketSeconds))} · UTC</span>
            ${SEVERITIES_TOP_DOWN.map((severity) => `<span class="legend-item"><span class="legend-swatch severity-${severity}"></span>${severity}</span>`).join("")}
        </div>`;
    }

    // "2026-11-15 18:00:00 → 18:23:59 UTC · 34 eventos (2 error, 32 info)"
    #getBucketInfo(bar, fromTo) {
        const counts = SEVERITIES_TOP_DOWN
            .map((severity) => bar.segments.find((segment) => segment.severity === severity))
            .filter(Boolean)
            .map((segment) => `${segment.count} ${segment.severity}`);
        return `${fromTo.from} → ${fromTo.to} UTC · ${bar.total} eventos${counts.length ? ` (${counts.join(", ")})` : ""}`;
    }

    #renderHistogramInfo(text) {
        this.#elements.pEventsHistogramInfo.textContent = text;
    }

    #onHistogramHover(event) {
        const bar = event.target.closest?.("[data-info]");
        if (bar) this.#renderHistogramInfo(bar.dataset.info);
    }

    #onHistogramKeydown(event) {
        if (event.key !== "Enter" && event.key !== " ") return;
        const bar = event.target.closest?.(`[data-action="${ACTION_BUCKET}"]`);
        if (!bar) return;
        event.preventDefault();
        this.#goToBucket(bar);
    }

    #goToBucket(bar) {
        this.#goToState(this.#eventsQueryParser.getStateWith(this.#state, { range: "", from: bar.dataset.from, to: bar.dataset.to }));
    }

    // ---- facetas ----

    #renderFacetsList() {
        const h = this.#htmler;
        const facets = this.#facets ?? {};
        this.#elements.divEventsFacets.innerHTML = EVENT_FACETS.map((eventFacet, facetIndex) => {
            const facetValues = Array.isArray(facets[eventFacet.facet]) ? facets[eventFacet.facet] : [];
            const maxCount = facetValues.reduce((max, facetValue) => Math.max(max, Number(facetValue.count) || 0), 0) || 1;
            return `<div class="facet">
                <h3>2.${facetIndex + 1} ${h.getEscaped(eventFacet.label)}</h3>
                ${facetValues.length === 0
                    ? `<p class="muted facet-empty">sin valores</p>`
                    : `<ul>${facetValues.map((facetValue) => this.#getFacetValueHtml(eventFacet, facetValue, maxCount)).join("")}</ul>`}
            </div>`;
        }).join("");
    }

    #getFacetValueHtml(eventFacet, facetValue, maxCount) {
        const h = this.#htmler;
        // la API dice con que campo y valor se filtra (un nombre filtra por su uuid); sin eso, el propio valor
        const filterField = EVENT_FILTER_FIELDS.includes(facetValue.filter_field) ? facetValue.filter_field : eventFacet.filterField;
        const filterValue = String(facetValue.filter_value ?? (eventFacet.isName ? "" : facetValue.value ?? ""));
        const isIncluded = (this.#state.include[filterField] ?? []).includes(filterValue);
        const isExcluded = (this.#state.exclude[filterField] ?? []).includes(filterValue);
        const widthPercent = Math.max(FACET_BAR_MIN_PERCENT, Math.round((Number(facetValue.count) || 0) / maxCount * PERCENT));
        return `<li class="facet-value${isIncluded ? " is-included" : ""}${isExcluded ? " is-excluded" : ""}">
            <span class="facet-bar" style="width:${widthPercent}%"></span>
            <span class="facet-label" title="${h.getEscaped(facetValue.value)}">${h.getEscaped(facetValue.value)}</span>
            <span class="facet-count">${this.#numberFormatter.getNumber(facetValue.count)}</span>
            ${filterValue === "" ? "" : this.#getFilterButtonsHtml(filterField, filterValue)}
        </li>`;
    }

    #getFilterButtonsHtml(field, value) {
        const h = this.#htmler;
        const filterDataAttributes = `data-action="${ACTION_FILTER}" data-field="${h.getEscaped(field)}" data-value="${h.getEscaped(value)}"`;
        return `<span class="filter-buttons">
            <button type="button" class="filter-button" ${filterDataAttributes} data-excluded="0" aria-label="Incluir este valor" title="${h.getEscaped(EventsTextEnum.FILTER_INCLUDE_TITLE)}">+</button>
            <button type="button" class="filter-button" ${filterDataAttributes} data-excluded="1" aria-label="Excluir este valor" title="${h.getEscaped(EventsTextEnum.FILTER_EXCLUDE_TITLE)}">−</button>
        </span>`;
    }

    // ---- tabla ----

    #renderTable() {
        const h = this.#htmler;
        const eventsPage = this.#eventsPage;
        if (!eventsPage) return;
        if (eventsPage.events.length === 0) {
            this.#elements.divEventsTable.innerHTML = `<p class="empty">Sin eventos con este rango y estos filtros.</p>`;
            return;
        }
        const columns = this.#state.columns ?? [];
        const firstPosition = (eventsPage.page - 1) * eventsPage.pageSize;
        this.#elements.divEventsTable.innerHTML = `<div class="table-wrap table-scroll"><table class="table table-events">
            <thead><tr>
                <th class="num">#</th><th>Fecha (UTC)</th>${columns.length ? this.#getColumnsHeaderHtml(columns) : `<th>Gravedad</th><th>Proyecto / agente</th><th>Fuente</th><th>Mensaje</th>`}
            </tr></thead>
            <tbody>${eventsPage.events.map((event, index) => {
                const eventId = String(event[EventsKeyEnum.EVENT_ID]);
                const isExpanded = this.#expandedEventIds.has(eventId);
                return `<tr class="event-row${isExpanded ? " is-expanded" : ""}">
                    <td class="num"><button type="button" class="row-toggle" data-action="${ACTION_ROW_TOGGLE}" data-event-id="${h.getEscaped(eventId)}"
                        aria-expanded="${isExpanded}" aria-label="Desplegar el evento" title="Ver todos sus campos">${isExpanded ? "▾" : "▸"} ${firstPosition + index + 1}</button></td>
                    <td class="nowrap mono">${h.getEscaped(this.#dateTimer.getUtcDateTime(event[EventsKeyEnum.OCCURRED_AT]))}</td>
                    ${columns.length ? this.#getColumnsCellsHtml(event, columns, isExpanded) : this.#getDefaultCellsHtml(event, isExpanded)}
                </tr>${isExpanded ? this.#getEventDetailHtml(event, columns) : ""}`;
            }).join("")}</tbody>
        </table></div>`;
    }

    #getDefaultCellsHtml(event, isExpanded) {
        const h = this.#htmler;
        return `<td>${h.getBadge(event[EventsKeyEnum.SEVERITY])}</td>
            <td>${h.getEscaped(event[EventsKeyEnum.PROJECT_NAME])}<br><span class="muted">${h.getEscaped(event[EventsKeyEnum.AGENT_NAME])}</span></td>
            <td>${h.getEscaped(event[EventsKeyEnum.SOURCE_NAME])}<br><span class="muted mono">${h.getEscaped(event[EventsKeyEnum.SOURCE_TYPE])}</span></td>
            <td class="message"><div class="${isExpanded ? "" : "is-clamped"}">${h.getEscaped(event[EventsKeyEnum.MESSAGE])}</div></td>`;
    }

    /**
     * Cabecera de las columnas elegidas (como en Discover): el campo y sus botones para moverla o quitarla; al final,
     * volver a las columnas de siempre.
     */
    #getColumnsHeaderHtml(columns) {
        const h = this.#htmler;
        const columnsHtml = columns.map((column, index) => {
            const columnDataAttribute = `data-column="${h.getEscaped(column)}"`;
            return `<th class="column-chosen"><span class="column-name mono">${h.getEscaped(column)}</span>
                <span class="column-buttons">
                    <button type="button" class="column-button" data-action="${ACTION_COLUMN_MOVE}" ${columnDataAttribute} data-offset="-1"
                        title="${h.getEscaped(EventsTextEnum.COLUMN_MOVE_LEFT_TITLE)}" aria-label="${h.getEscaped(EventsTextEnum.COLUMN_MOVE_LEFT_TITLE)}"${index === 0 ? " disabled" : ""}>‹</button>
                    <button type="button" class="column-button" data-action="${ACTION_COLUMN_MOVE}" ${columnDataAttribute} data-offset="1"
                        title="${h.getEscaped(EventsTextEnum.COLUMN_MOVE_RIGHT_TITLE)}" aria-label="${h.getEscaped(EventsTextEnum.COLUMN_MOVE_RIGHT_TITLE)}"${index === columns.length - 1 ? " disabled" : ""}>›</button>
                    <button type="button" class="column-button" data-action="${ACTION_COLUMN_TOGGLE}" ${columnDataAttribute}
                        title="${h.getEscaped(EventsTextEnum.COLUMN_REMOVE_TITLE)}" aria-label="${h.getEscaped(EventsTextEnum.COLUMN_REMOVE_TITLE)}">×</button>
                </span></th>`;
        }).join("");
        return `${columnsHtml}<th class="column-reset"><button type="button" class="column-button" data-action="${ACTION_COLUMNS_RESET}"
            title="${h.getEscaped(EventsTextEnum.COLUMNS_RESET)}" aria-label="${h.getEscaped(EventsTextEnum.COLUMNS_RESET)}">↺</button></th>`;
    }

    #getColumnsCellsHtml(event, columns, isExpanded) {
        const h = this.#htmler;
        const cellsHtml = columns.map((column) => {
            const columnValue = this.#eventFieldsReader.getColumnValue(event, column);
            if (column === EventFilterFieldEnum.SEVERITY) return `<td>${h.getBadge(columnValue.value)}</td>`;
            const text = columnValue.isDate ? this.#dateTimer.getUtcDateTime(columnValue.value) : columnValue.value;
            return `<td class="message"><div class="${isExpanded ? "" : "is-clamped"}">${h.getEscaped(text)}</div></td>`;
        }).join("");
        return `${cellsHtml}<td></td>`;
    }

    /**
     * Todos los campos del evento y sus attributes como clave / valor: los filtrables llevan + / − (añadir como
     * filtro) y todos el boton de añadir (o quitar) como columna del listado.
     */
    #getEventDetailHtml(event, columns) {
        const h = this.#htmler;
        const colspan = columns.length ? FIXED_TABLE_COLUMNS + columns.length + 1 : DEFAULT_TABLE_COLUMNS;
        const rows = this.#eventFieldsReader.getFieldRows(event);
        return `<tr class="event-detail"><td colspan="${colspan}">
            <table class="kv"><tbody>${rows.map((row) => `<tr>
                <th>${h.getEscaped(row.field)}</th>
                <td class="kv-actions">${this.#getColumnButtonHtml(row.field, columns.includes(row.field))}${row.filterField ? this.#getFilterButtonsHtml(row.filterField, row.filterValue) : ""}</td>
                <td class="kv-value">${h.getEscaped(row.isDate ? this.#dateTimer.getUtcDateTime(row.value) : row.value)}</td>
            </tr>`).join("")}</tbody></table>
        </td></tr>`;
    }

    #getColumnButtonHtml(field, isChosen) {
        const h = this.#htmler;
        const title = isChosen ? EventsTextEnum.COLUMN_REMOVE_TITLE : EventsTextEnum.COLUMN_ADD_TITLE;
        return `<button type="button" class="filter-button column-toggle${isChosen ? " is-chosen" : ""}" data-action="${ACTION_COLUMN_TOGGLE}"
            data-column="${h.getEscaped(field)}" aria-pressed="${isChosen}" aria-label="${h.getEscaped(title)}" title="${h.getEscaped(title)}">▥</button>`;
    }

    // ---- eventos del DOM ----

    #onClick(event) {
        const target = event.target.closest("[data-action]");
        if (!target) return;
        const dataset = target.dataset;
        const isExcluded = dataset.excluded === "1";
        switch (dataset.action) {
            case ACTION_FILTER:
                this.#goToState(isExcluded
                    ? this.#eventsQueryParser.getStateWithExcludedFilter(this.#state, dataset.field, dataset.value)
                    : this.#eventsQueryParser.getStateWithIncludedFilter(this.#state, dataset.field, dataset.value));
                return;
            case ACTION_PILL_INVERT:
                this.#goToState(isExcluded
                    ? this.#eventsQueryParser.getStateWithIncludedFilter(this.#state, dataset.field, dataset.value)
                    : this.#eventsQueryParser.getStateWithExcludedFilter(this.#state, dataset.field, dataset.value));
                return;
            case ACTION_PILL_REMOVE:
                this.#goToState(this.#eventsQueryParser.getStateWithoutFilter(this.#state, dataset.field, dataset.value));
                return;
            case ACTION_PILLS_CLEAR:
                this.#goToState(this.#eventsQueryParser.getStateWithoutFilters(this.#state));
                return;
            case ACTION_BUCKET:
                this.#goToBucket(target);
                return;
            case ACTION_COLUMN_TOGGLE:
                this.#goToState(this.#eventsQueryParser.getStateWithColumnToggled(this.#state, dataset.column));
                return;
            case ACTION_COLUMN_MOVE:
                this.#goToState(this.#eventsQueryParser.getStateWithColumnMoved(this.#state, dataset.column, Number(dataset.offset)));
                return;
            case ACTION_COLUMNS_RESET:
                this.#goToState(this.#eventsQueryParser.getStateWithoutColumns(this.#state));
                return;
            case ACTION_ROW_TOGGLE:
                this.#toggleRow(dataset.eventId);
                return;
            default:
        }
    }

    #toggleRow(eventId) {
        if (this.#expandedEventIds.has(eventId)) {
            this.#expandedEventIds.delete(eventId);
        }
        else {
            this.#expandedEventIds.add(eventId);
        }
        this.#renderTable();
    }

    #onQuerySubmit(event) {
        event.preventDefault();
        this.#goToState(this.#eventsQueryParser.getStateWith(this.#state, { search: this.#elements.inputEventsSearch.value.trim() }));
    }

    #onRangeChange() {
        const range = this.#elements.selectEventsRange.value;
        if (range !== TimeRangeEnum.CUSTOM) {
            this.#goToState(this.#eventsQueryParser.getStateWith(this.#state, { range, from: "", to: "" }));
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
        this.#goToState(this.#eventsQueryParser.getStateWith(this.#state, { range: "", from, to }));
    }

    #renderRangeErrors(text) {
        this.#elements.pEventsRangeErrors.textContent = text;
        this.#elements.pEventsRangeErrors.classList.toggle(CSS_HIDDEN, text === "");
    }

    /**
     * Paginador de enlaces, arriba y abajo de la tabla: cada enlace lleva el hash de su pagina (se puede abrir en otra
     * pestaña). Sin pagina anterior o siguiente, el texto queda apagado y sin enlace. Sin pagina cargada, vacio.
     */
    #renderPager() {
        const eventsPage = this.#eventsPage;
        const pagerHtml = eventsPage ? this.#getPagerHtml(eventsPage) : "";
        this.#elements.navEventsPagerTop.innerHTML = pagerHtml;
        this.#elements.navEventsPagerBottom.innerHTML = pagerHtml;
    }

    /**
     * @param {{page: number, hasMore: boolean}} eventsPage
     * @returns {string}
     */
    #getPagerHtml(eventsPage) {
        const hasPrevious = eventsPage.page > EventsPaginationEnum.FIRST_PAGE;
        const previousHtml = hasPrevious
            ? this.#getPagerLinkHtml(EventsTextEnum.PAGER_PREVIOUS, eventsPage.page - 1, PAGER_REL_PREVIOUS)
            : this.#getDisabledPagerLinkHtml(EventsTextEnum.PAGER_PREVIOUS);
        const nextHtml = eventsPage.hasMore
            ? this.#getPagerLinkHtml(EventsTextEnum.PAGER_NEXT, eventsPage.page + 1, PAGER_REL_NEXT)
            : this.#getDisabledPagerLinkHtml(EventsTextEnum.PAGER_NEXT);
        const pageText = this.#textFormatter.getFormatted(EventsTextEnum.PAGER_PAGE, eventsPage.page);
        return `${previousHtml}
            <span class="pager-page muted">${this.#htmler.getEscaped(pageText)}</span>
            <span class="pager-loading">${this.#htmler.getEscaped(EventsTextEnum.PAGER_LOADING)}</span>
            ${nextHtml}`;
    }

    /**
     * @param {string} text
     * @param {number} page
     * @param {string} rel PAGER_REL_PREVIOUS | PAGER_REL_NEXT
     * @returns {string}
     */
    #getPagerLinkHtml(text, page, rel) {
        const h = this.#htmler;
        const hash = this.#eventsQueryParser.getHash(this.#eventsQueryParser.getStateWith(this.#state, { page }));
        return `<a class="pager-link" href="${h.getEscaped(hash)}" rel="${rel}">${h.getEscaped(text)}</a>`;
    }

    /**
     * Sin pagina anterior o siguiente: el texto, sin enlace.
     * @param {string} text
     * @returns {string}
     */
    #getDisabledPagerLinkHtml(text) {
        return `<span class="pager-link is-disabled" aria-disabled="true">${this.#htmler.getEscaped(text)}</span>`;
    }

    /**
     * Estado nuevo = hash nuevo. Mismo hash: no hay hashchange, se pide repintar igual.
     * @param {Object} state
     */
    #goToState(state) {
        const nextHash = this.#eventsQueryParser.getHash(state);
        if (window.location.hash === nextHash) {
            window.dispatchEvent(new HashChangeEvent("hashchange"));
            return;
        }
        window.location.hash = nextHash;
    }
}
