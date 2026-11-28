import { TimeUnitEnum } from "/js/Modules/Shared/Domain/Enums/TimeUnitEnum.js";
import { DateTimer } from "/js/Modules/Shared/Infrastructure/Components/DateTimer.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";
import { NavigationView } from "/js/Modules/Shared/Infrastructure/Views/NavigationView.js";

import { CveSeverityEnum } from "/js/Modules/Cves/Domain/Enums/CveSeverityEnum.js";
import { CvesEventEnum } from "/js/Modules/Cves/Domain/Enums/CvesEventEnum.js";
import { CvesFormatEnum } from "/js/Modules/Cves/Domain/Enums/CvesFormatEnum.js";
import { CvesKeyEnum } from "/js/Modules/Cves/Domain/Enums/CvesKeyEnum.js";
import { CvesTextEnum } from "/js/Modules/Cves/Domain/Enums/CvesTextEnum.js";
import { CveSeverityResolver } from "/js/Modules/Cves/Domain/Services/CveSeverityResolver.js";

const CSS_HIDDEN = "hidden";

/**
 * Pantalla Vulnerabilidades (#/cves): todas las piezas de infra de todos los agentes con sus CVE. Una fila por pieza
 * (agente, aplicacion, version) y, dentro, sus CVE: enlace a la fuente original (NVD u OSV), gravedad, EPSS, si ya se
 * explota (KEV) y en que version se arregla; "Ficha" lleva a #/cves/<cve_id>. Cabecera con la ultima y la siguiente
 * comprobacion del backend y un resumen. Filtros de texto, gravedad minima, solo con CVE y solo lo expuesto (html fijo:
 * el auto-refresco no pierde lo escrito). Una sola instancia: guarda las referencias al DOM.
 */
export class CvesView {

    static #instance = null;

    #dispatcher;
    #dateTimer;
    #htmler;
    #textFormatter;
    #navigationView;
    #cveSeverityResolver;
    #elements = {};
    // filas con el resto de sus CVE desplegado ("… y N más"): sobreviven al auto-refresco
    #expandedComponentKeys = new Set();

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#dateTimer = DateTimer.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#navigationView = NavigationView.getInstance();
        this.#cveSeverityResolver = CveSeverityResolver.getInstance();
    }

    /**
     * @returns {CvesView}
     */
    static getInstance() {
        CvesView.#instance ??= new CvesView();
        return CvesView.#instance;
    }

    init() {
        this.#elements = {
            spanCvesCount: document.getElementById("span-cves-count"),
            pCvesChecked: document.getElementById("p-cves-checked"),
            pCvesSummary: document.getElementById("p-cves-summary"),
            formCvesFilters: document.getElementById("form-cves-filters"),
            inputFilterCveText: document.getElementById("input-filter-cve-text"),
            selectFilterCveSeverity: document.getElementById("select-filter-cve-severity"),
            checkboxFilterCveOnlyWithCves: document.getElementById("checkbox-filter-cve-only-with-cves"),
            checkboxFilterCveOnlyExposed: document.getElementById("checkbox-filter-cve-only-exposed"),
            buttonClearCvesFilters: document.getElementById("button-clear-cves-filters"),
            pCvesErrors: document.getElementById("p-cves-errors"),
            pCvesEmpty: document.getElementById("p-cves-empty"),
            divCvesTable: document.getElementById("div-cves-table"),
        };
        const h = this.#htmler;
        this.#elements.selectFilterCveSeverity.innerHTML = `<option value="">${h.getEscaped(CvesTextEnum.SEVERITY_ANY)}</option>`
            + CveSeverityEnum.VALUES.filter((severity) => severity !== CveSeverityEnum.UNKNOWN)
                .map((severity) => `<option value="${h.getEscaped(severity)}">${h.getEscaped(this.#textFormatter.getFormatted(CvesTextEnum.SEVERITY_FROM, CveSeverityEnum.LABELS[severity]))}</option>`)
                .join("");
        this.#elements.formCvesFilters.addEventListener("submit", (event) => event.preventDefault());
        this.#elements.inputFilterCveText.addEventListener("input", () => this.#dispatchFiltersChanged());
        [this.#elements.selectFilterCveSeverity, this.#elements.checkboxFilterCveOnlyWithCves, this.#elements.checkboxFilterCveOnlyExposed]
            .forEach((element) => element.addEventListener("change", () => this.#dispatchFiltersChanged()));
        this.#elements.buttonClearCvesFilters.addEventListener("click", () => {
            this.#elements.formCvesFilters.reset();
            this.#dispatchFiltersChanged();
        });
        // "toggle" no burbujea: se escucha en captura
        this.#elements.divCvesTable.addEventListener("toggle", (event) => {
            const componentKey = event.target instanceof HTMLDetailsElement ? event.target.dataset.componentKey : undefined;
            if (componentKey === undefined) return;
            if (event.target.open) this.#expandedComponentKeys.add(componentKey);
            else this.#expandedComponentKeys.delete(componentKey);
        }, true);
    }

    /**
     * @returns {{cveText: string, cveSeverity: string, isOnlyWithCves: boolean, isOnlyExposed: boolean}}
     */
    getFilters() {
        return {
            cveText: this.#elements.inputFilterCveText.value,
            cveSeverity: this.#elements.selectFilterCveSeverity.value,
            isOnlyWithCves: this.#elements.checkboxFilterCveOnlyWithCves.checked,
            isOnlyExposed: this.#elements.checkboxFilterCveOnlyExposed.checked,
        };
    }

    /**
     * @param {string} checkedAt UTC de la ultima comprobacion ("" = aun ninguna)
     * @param {string} nextCheckAt UTC de la siguiente ("" = apagada)
     * @param {number} checkIntervalSeconds
     */
    renderCheck(checkedAt, nextCheckAt, checkIntervalSeconds) {
        const checkTextParts = [checkedAt
            ? this.#textFormatter.getFormatted(CvesTextEnum.CHECKED_AT, this.#dateTimer.getUtcDateTime(checkedAt))
            : CvesTextEnum.NEVER_CHECKED];
        if (nextCheckAt) {
            checkTextParts.push(this.#getNextCheckText(this.#dateTimer.getUtcDateTime(nextCheckAt), checkIntervalSeconds));
        }
        this.#elements.pCvesChecked.textContent = checkTextParts.join(" · ");
    }

    // por debajo de una hora el intervalo va en minutos: en horas redondeadas saldria "cada 0 h"
    #getNextCheckText(nextCheckDateTime, checkIntervalSeconds) {
        if (checkIntervalSeconds < TimeUnitEnum.SECONDS_PER_HOUR) {
            return this.#textFormatter.getFormatted(
                CvesTextEnum.NEXT_CHECK_AT_MINUTES, nextCheckDateTime, Math.ceil(checkIntervalSeconds / TimeUnitEnum.SECONDS_PER_MINUTE)
            );
        }
        return this.#textFormatter.getFormatted(
            CvesTextEnum.NEXT_CHECK_AT, nextCheckDateTime, Math.round(checkIntervalSeconds / TimeUnitEnum.SECONDS_PER_HOUR)
        );
    }

    /**
     * @param {Object[]} filteredComponents los que cumplen los filtros (tal cual los da la API)
     * @param {number} componentsTotal todos, sin filtrar
     * @param {boolean} hasFilters
     * @param {{components: number, withCves: number, criticalCves: number, kevCves: number}} summary
     */
    renderComponents(filteredComponents, componentsTotal, hasFilters, summary) {
        this.#elements.spanCvesCount.textContent = filteredComponents.length === componentsTotal
            ? this.#textFormatter.getFormatted(CvesTextEnum.COUNT_ALL, componentsTotal)
            : this.#textFormatter.getFormatted(CvesTextEnum.COUNT_FILTERED, filteredComponents.length, componentsTotal);
        this.#elements.pCvesSummary.textContent = this.#textFormatter.getFormatted(
            CvesTextEnum.SUMMARY, summary.components, summary.withCves, summary.criticalCves, summary.kevCves
        );
        this.#elements.pCvesEmpty.textContent = hasFilters ? CvesTextEnum.LIST_NO_MATCHES : CvesTextEnum.LIST_EMPTY;
        this.#elements.pCvesEmpty.classList.toggle(CSS_HIDDEN, filteredComponents.length > 0);
        this.#elements.divCvesTable.classList.toggle(CSS_HIDDEN, filteredComponents.length === 0);
        this.#elements.divCvesTable.innerHTML = filteredComponents.length === 0 ? "" : this.#getTableHtml(filteredComponents);
    }

    /**
     * @param {string[]} errors
     */
    renderErrors(errors) {
        this.#elements.pCvesErrors.textContent = errors.join(" · ");
        this.#elements.pCvesErrors.classList.toggle(CSS_HIDDEN, errors.length === 0);
    }

    #getTableHtml(components) {
        const h = this.#htmler;
        return `<table class="table table-crud table-cves">
            <thead><tr>
                <th>${h.getEscaped(CvesTextEnum.COLUMN_AGENT)}</th><th>${h.getEscaped(CvesTextEnum.COLUMN_APPLICATION)}</th><th>${h.getEscaped(CvesTextEnum.COLUMN_VERSION)}</th><th>${h.getEscaped(CvesTextEnum.COLUMN_CVE)}</th>
            </tr></thead>
            <tbody>${components.map((component) => this.#getRowHtml(component)).join("")}</tbody>
        </table>`;
    }

    #getRowHtml(component) {
        const h = this.#htmler;
        const version = String(component[CvesKeyEnum.VERSION] ?? "");
        const isExposed = component[CvesKeyEnum.IS_EXPOSED] === true;
        const placeParts = [component[CvesKeyEnum.ORIGIN], component[CvesKeyEnum.NAME]].map((value) => String(value ?? "")).filter(Boolean);
        const eolHtml = component[CvesKeyEnum.IS_EOL] === true
            ? `<div class="row-sub"><span class="badge badge-error">${h.getEscaped(component[CvesKeyEnum.EOL_DATE]
                ? this.#textFormatter.getFormatted(CvesTextEnum.EOL, component[CvesKeyEnum.EOL_DATE])
                : CvesTextEnum.EOL_UNKNOWN_DATE)}</span></div>`
            : "";
        return `<tr>
            <td><span class="row-title">${h.getEscaped(component[CvesKeyEnum.HOST_NAME] || component[CvesKeyEnum.AGENT_NAME])}</span>
                <div class="row-sub">${h.getEscaped(component[CvesKeyEnum.AGENT_NAME])} · ${h.getEscaped(component[CvesKeyEnum.PROJECT_NAME])}</div></td>
            <td><strong>${h.getEscaped(component[CvesKeyEnum.PRODUCT])}</strong>
                <div class="row-sub">${h.getEscaped(placeParts.join(" "))}</div>
                <div class="row-sub"><span class="badge ${isExposed ? "badge-warning" : "badge-debug"}">${h.getEscaped(isExposed ? CvesTextEnum.EXPOSED : CvesTextEnum.INTERNAL)}</span></div></td>
            <td class="mono nowrap">${version ? h.getEscaped(version) : `<span class="muted">${h.getEscaped(CvesTextEnum.NO_VERSION)}</span>`}${eolHtml}</td>
            <td>${this.#getCvesHtml(component)}</td>
        </tr>`;
    }

    #getCvesHtml(component) {
        const h = this.#htmler;
        const cves = Array.isArray(component[CvesKeyEnum.CVES]) ? component[CvesKeyEnum.CVES] : [];
        if (cves.length === 0) {
            const noCvesText = component[CvesKeyEnum.IS_SUPPORTED] === false ? CvesTextEnum.NOT_SUPPORTED : CvesTextEnum.NO_CVES;
            return `<span class="muted">${h.getEscaped(noCvesText)}</span>`;
        }
        // la primera a la vista; el resto, plegado tras un boton "… y N más"
        const [firstCve, ...otherCves] = cves;
        const componentKey = this.#getComponentKey(component);
        const isExpanded = this.#expandedComponentKeys.has(componentKey);
        const otherCvesHtml = otherCves.length === 0 ? "" : `<details class="cve-more" data-component-key="${h.getEscaped(componentKey)}"${isExpanded ? " open" : ""}>
            <summary class="button button-small"><span class="cve-more-closed">${h.getEscaped(this.#textFormatter.getFormatted(CvesTextEnum.MORE_CVES, otherCves.length))}</span><span class="cve-more-open">${h.getEscaped(CvesTextEnum.LESS_CVES)}</span></summary>
            <ul class="cve-list">${otherCves.map((cve) => this.#getCveHtml(cve)).join("")}</ul>
        </details>`;
        return `<ul class="cve-list">${this.#getCveHtml(firstCve)}</ul>${otherCvesHtml}`;
    }

    // una pieza de infra: agente + origen + nombre + producto + version
    #getComponentKey(component) {
        return [CvesKeyEnum.AGENT_UUID, CvesKeyEnum.ORIGIN, CvesKeyEnum.NAME, CvesKeyEnum.PRODUCT, CvesKeyEnum.VERSION]
            .map((key) => String(component[key] ?? ""))
            .join("|");
    }

    #getCveHtml(cve) {
        const h = this.#htmler;
        const cveId = String(cve[CvesKeyEnum.CVE_ID] ?? "");
        const severity = this.#cveSeverityResolver.getSeverity(cve);
        const cvssScore = cve[CvesKeyEnum.CVSS_SCORE];
        const severityText = `${CveSeverityEnum.LABELS[severity]}${cvssScore === null || cvssScore === undefined ? "" : ` ${Number(cvssScore).toFixed(1)}`}`;
        const epss = cve[CvesKeyEnum.EPSS];
        const fixedVersion = String(cve[CvesKeyEnum.FIXED_VERSION] ?? "");
        const cveMetaText = [
            epss === null || epss === undefined ? "" : this.#textFormatter.getFormatted(CvesTextEnum.EPSS, (Number(epss) * CvesFormatEnum.PERCENT).toFixed(1)),
            fixedVersion ? this.#textFormatter.getFormatted(CvesTextEnum.FIXED_IN, fixedVersion) : CvesTextEnum.FIXED_UNKNOWN,
        ].filter(Boolean).join(" · ");
        // sin url de la fuente, el id va sin enlace (un href vacio llevaria a esta misma pagina)
        const sourceUrl = String(cve[CvesKeyEnum.SOURCE_URL] ?? "");
        const htmlCveId = sourceUrl
            ? `<a class="mono" href="${h.getEscaped(sourceUrl)}" target="_blank" rel="noopener noreferrer">${h.getEscaped(cveId)}</a>`
            : `<span class="mono">${h.getEscaped(cveId)}</span>`;
        return `<li class="cve-item">
            <div class="cve-head">
                ${htmlCveId}
                <span class="badge badge-${h.getEscaped(CveSeverityEnum.BADGES[severity])}">${h.getEscaped(severityText)}</span>
                ${cve[CvesKeyEnum.IS_KEV] === true ? `<span class="badge badge-critical">${h.getEscaped(CvesTextEnum.KEV)}</span>` : ""}
                <a class="button button-small button-view" href="${h.getEscaped(this.#navigationView.getCveDetailHash(cveId))}">${h.getEscaped(CvesTextEnum.OPEN_DETAIL)}</a>
            </div>
            <div class="row-sub">${h.getEscaped(cveMetaText)}</div>
            ${cve[CvesKeyEnum.SUMMARY] ? `<div class="row-sub cve-summary">${h.getEscaped(cve[CvesKeyEnum.SUMMARY])}</div>` : ""}
        </li>`;
    }

    #dispatchFiltersChanged() {
        this.#dispatcher.dispatch(CvesEventEnum.CVES_FILTERS_CHANGED, { filters: this.getFilters() });
    }
}
