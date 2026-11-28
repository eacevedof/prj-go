import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { NumberFormatter } from "/js/Modules/Shared/Infrastructure/Components/NumberFormatter.js";

import { EVENT_FACETS, EVENT_FILTER_FIELDS } from "/js/Modules/Events/Domain/Enums/EventFilterFieldEnum.js";
import { EventsFiltersView } from "/js/Modules/Events/Infrastructure/Views/EventsFiltersView.js";

// barra de un valor de faceta: en % del mas repetido, con un minimo para que se vea
const FACET_BAR_MIN_PERCENT = 2;
const PERCENT = 100;

/**
 * Panel lateral de campos del visor de eventos: los valores mas repetidos de cada faceta con su barra y sus botones
 * + / − (los de EventsFiltersView, que los atiende). Una sola instancia: guarda las referencias al DOM y las ultimas
 * facetas.
 */
export class EventsFacetsView {

    static #instance = null;

    #htmler;
    #numberFormatter;
    #eventsFiltersView;
    #elements = {};
    #facets = null;

    constructor() {
        this.#htmler = Htmler.getInstance();
        this.#numberFormatter = NumberFormatter.getInstance();
        this.#eventsFiltersView = EventsFiltersView.getInstance();
    }

    /**
     * @returns {EventsFacetsView}
     */
    static getInstance() {
        EventsFacetsView.#instance ??= new EventsFacetsView();
        return EventsFacetsView.#instance;
    }

    init() {
        this.#elements = {
            divEventsFacets: document.getElementById("div-events-facets"),
        };
    }

    /**
     * Los nombres que traen (agent_name, project_name) los aprende EventsFiltersView.renderNamesOfFacets.
     * @param {Object} facets {campo: [{value, filter_field, filter_value, count}]}
     */
    renderFacets(facets) {
        this.#facets = facets;
        this.#renderFacetsList();
    }

    /**
     * @param {string[]} errors
     */
    renderFacetsErrors(errors) {
        this.#facets = null;
        this.#elements.divEventsFacets.innerHTML = `<p class="error">Campos: ${this.#htmler.getEscaped(errors.join(" · "))}</p>`;
    }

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
        const isIncluded = (this.#eventsFiltersView.getState().include[filterField] ?? []).includes(filterValue);
        const isExcluded = (this.#eventsFiltersView.getState().exclude[filterField] ?? []).includes(filterValue);
        const widthPercent = Math.max(FACET_BAR_MIN_PERCENT, Math.round((Number(facetValue.count) || 0) / maxCount * PERCENT));
        return `<li class="facet-value${isIncluded ? " is-included" : ""}${isExcluded ? " is-excluded" : ""}">
            <span class="facet-bar" style="width:${widthPercent}%"></span>
            <span class="facet-label" title="${h.getEscaped(facetValue.value)}">${h.getEscaped(facetValue.value)}</span>
            <span class="facet-count">${this.#numberFormatter.getNumber(facetValue.count)}</span>
            ${filterValue === "" ? "" : this.#eventsFiltersView.getFilterButtonsHtml(filterField, filterValue)}
        </li>`;
    }
}
