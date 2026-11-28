import { DateTimer } from "/js/Modules/Shared/Infrastructure/Components/DateTimer.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";

import { EventFilterFieldEnum } from "/js/Modules/Events/Domain/Enums/EventFilterFieldEnum.js";
import { EventsKeyEnum } from "/js/Modules/Events/Domain/Enums/EventsKeyEnum.js";
import { EventsPaginationEnum } from "/js/Modules/Events/Domain/Enums/EventsPaginationEnum.js";
import { EventsTextEnum } from "/js/Modules/Events/Domain/Enums/EventsTextEnum.js";
import { EventFieldsReader } from "/js/Modules/Events/Domain/Services/EventFieldsReader.js";
import { EventsQueryParser } from "/js/Modules/Events/Domain/Services/EventsQueryParser.js";
import { EventsFiltersView } from "/js/Modules/Events/Infrastructure/Views/EventsFiltersView.js";

const CSS_HIDDEN = "hidden";
const CSS_IS_LOADING = "is-loading";
const ACTION_ROW_TOGGLE = "row-toggle";
const ACTION_COLUMN_TOGGLE = "column-toggle";
const ACTION_COLUMN_MOVE = "column-move";
const ACTION_COLUMNS_RESET = "columns-reset";
// columnas de siempre (#, fecha, gravedad, proyecto / agente, fuente, mensaje); con columnas elegidas: #, fecha y las elegidas
const DEFAULT_TABLE_COLUMNS = 6;
const FIXED_TABLE_COLUMNS = 2;
// rel de los enlaces del paginador
const PAGER_REL_PREVIOUS = "prev";
const PAGER_REL_NEXT = "next";

/**
 * Tabla del visor de eventos: filas desplegables (todos los campos del evento y sus attributes, con + / − de
 * EventsFiltersView), columnas elegidas (como en Discover) y paginador de enlaces arriba y abajo. El refresco respeta
 * las filas desplegadas. Una sola instancia: guarda las referencias al DOM y la ultima pagina pintada.
 */
export class EventsTableView {

    static #instance = null;

    #dateTimer;
    #htmler;
    #textFormatter;
    #eventFieldsReader;
    #eventsQueryParser;
    #eventsFiltersView;
    #elements = {};
    #eventsPage = null;
    #expandedEventIds = new Set();

    constructor() {
        this.#dateTimer = DateTimer.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#eventFieldsReader = EventFieldsReader.getInstance();
        this.#eventsQueryParser = EventsQueryParser.getInstance();
        this.#eventsFiltersView = EventsFiltersView.getInstance();
    }

    /**
     * @returns {EventsTableView}
     */
    static getInstance() {
        EventsTableView.#instance ??= new EventsTableView();
        return EventsTableView.#instance;
    }

    init() {
        this.#elements = {
            pEventsErrors: document.getElementById("p-events-errors"),
            divEventsTable: document.getElementById("div-events-table"),
            navEventsPagerTop: document.getElementById("nav-events-pager-top"),
            navEventsPagerBottom: document.getElementById("nav-events-pager-bottom"),
        };
        this.#elements.divEventsTable.addEventListener("click", (event) => this.#onClick(event));
    }

    /**
     * Los nombres que traen los aprende EventsFiltersView.renderNamesOfEvents.
     * @param {{events: Object[], page: number, pageSize: number, hasMore: boolean}} eventsPage
     */
    renderEvents(eventsPage) {
        const previousPage = this.#eventsPage?.page;
        this.#eventsPage = eventsPage;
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

    #renderTable() {
        const h = this.#htmler;
        const eventsPage = this.#eventsPage;
        if (!eventsPage) return;
        if (eventsPage.events.length === 0) {
            this.#elements.divEventsTable.innerHTML = `<p class="empty">Sin eventos con este rango y estos filtros.</p>`;
            return;
        }
        const columns = this.#eventsFiltersView.getState().columns ?? [];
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
                <td class="kv-actions">${this.#getColumnButtonHtml(row.field, columns.includes(row.field))}${row.filterField ? this.#eventsFiltersView.getFilterButtonsHtml(row.filterField, row.filterValue) : ""}</td>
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

    #onClick(event) {
        const target = event.target.closest("[data-action]");
        if (!target) return;
        const dataset = target.dataset;
        switch (dataset.action) {
            case ACTION_COLUMN_TOGGLE:
                this.#eventsFiltersView.goToState(this.#eventsQueryParser.getStateWithColumnToggled(this.#eventsFiltersView.getState(), dataset.column));
                return;
            case ACTION_COLUMN_MOVE:
                this.#eventsFiltersView.goToState(
                    this.#eventsQueryParser.getStateWithColumnMoved(this.#eventsFiltersView.getState(), dataset.column, Number(dataset.offset))
                );
                return;
            case ACTION_COLUMNS_RESET:
                this.#eventsFiltersView.goToState(this.#eventsQueryParser.getStateWithoutColumns(this.#eventsFiltersView.getState()));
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
        const hash = this.#eventsQueryParser.getHash(this.#eventsQueryParser.getStateWith(this.#eventsFiltersView.getState(), { page }));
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
}
