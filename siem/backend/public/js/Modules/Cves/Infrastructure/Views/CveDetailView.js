import { DateTimer } from "/js/Modules/Shared/Infrastructure/Components/DateTimer.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";
import { NavigationView } from "/js/Modules/Shared/Infrastructure/Views/NavigationView.js";

import { CveSeverityEnum } from "/js/Modules/Cves/Domain/Enums/CveSeverityEnum.js";
import { CvesFormatEnum } from "/js/Modules/Cves/Domain/Enums/CvesFormatEnum.js";
import { CvesKeyEnum } from "/js/Modules/Cves/Domain/Enums/CvesKeyEnum.js";
import { CvesTextEnum } from "/js/Modules/Cves/Domain/Enums/CvesTextEnum.js";
import { CveSeverityResolver } from "/js/Modules/Cves/Domain/Services/CveSeverityResolver.js";

const CSS_HIDDEN = "hidden";

/**
 * Ficha de una CVE (#/cves/<cve_id>): gravedad y CVSS, EPSS, KEV, fechas, resumen y descripcion, versiones afectadas
 * y arregladas, referencias (enlaces a las fuentes) y las piezas del inventario a las que afecta (agente, aplicacion,
 * version, expuesta y en que version se arregla). Una sola instancia: guarda las referencias al DOM.
 */
export class CveDetailView {

    static #instance = null;

    #dateTimer;
    #htmler;
    #textFormatter;
    #navigationView;
    #cveSeverityResolver;
    #elements = {};

    constructor() {
        this.#dateTimer = DateTimer.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
        this.#navigationView = NavigationView.getInstance();
        this.#cveSeverityResolver = CveSeverityResolver.getInstance();
    }

    /**
     * @returns {CveDetailView}
     */
    static getInstance() {
        CveDetailView.#instance ??= new CveDetailView();
        return CveDetailView.#instance;
    }

    init() {
        this.#elements = {
            pCveErrors: document.getElementById("p-cve-errors"),
            divCveDetail: document.getElementById("div-cve-detail"),
        };
    }

    /**
     * Sin datos (404): el aviso en lugar de la ficha.
     */
    renderNotFound() {
        this.#elements.divCveDetail.innerHTML = `<p class="empty">${this.#htmler.getEscaped(CvesTextEnum.DETAIL_NOT_FOUND)}</p>`;
    }

    /**
     * @param {string[]} errors
     */
    renderErrors(errors) {
        this.#elements.pCveErrors.textContent = errors.join(" · ");
        this.#elements.pCveErrors.classList.toggle(CSS_HIDDEN, errors.length === 0);
    }

    /**
     * @param {Object} cve la ficha tal cual la da la API (snake_case)
     */
    renderCve(cve) {
        const h = this.#htmler;
        this.#elements.divCveDetail.innerHTML = `
            <div class="card">
                <div class="card-head">
                    <div>
                        <h2>1 - ${h.getEscaped(cve[CvesKeyEnum.CVE_ID])}</h2>
                        <p class="card-sub">${h.getEscaped(cve[CvesKeyEnum.SUMMARY] ?? "")}</p>
                    </div>
                    <div class="cve-badges">${this.#getBadgesHtml(cve)}</div>
                </div>
                <div class="card-body">
                    <dl class="facts">${this.#getFactsHtml(cve)}</dl>
                    ${cve[CvesKeyEnum.DETAILS] ? `<div class="cve-details">${h.getEscaped(cve[CvesKeyEnum.DETAILS])}</div>` : ""}
                </div>
            </div>
            <div class="card">
                <div class="card-head"><div><h2>2 - ${h.getEscaped(CvesTextEnum.DETAIL_COMPONENTS_TITLE)}</h2></div></div>
                <div class="card-body">${this.#getComponentsHtml(cve)}</div>
            </div>
            <div class="card">
                <div class="card-head"><div><h2>3 - ${h.getEscaped(CvesTextEnum.DETAIL_AFFECTED_TITLE)}</h2></div></div>
                <div class="card-body">${this.#getAffectedHtml(cve)}</div>
            </div>
            <div class="card">
                <div class="card-head"><div><h2>4 - ${h.getEscaped(CvesTextEnum.DETAIL_REFERENCES_TITLE)}</h2></div></div>
                <div class="card-body">${this.#getReferencesHtml(cve)}</div>
            </div>`;
    }

    #getBadgesHtml(cve) {
        const h = this.#htmler;
        const severity = this.#cveSeverityResolver.getSeverity(cve);
        const cvssScore = cve[CvesKeyEnum.CVSS_SCORE];
        return `<span class="badge badge-${h.getEscaped(CveSeverityEnum.BADGES[severity])}">${h.getEscaped(CveSeverityEnum.LABELS[severity])}</span>
            ${cvssScore === null || cvssScore === undefined ? "" : `<span class="badge badge-version">${h.getEscaped(this.#textFormatter.getFormatted(CvesTextEnum.CVSS, Number(cvssScore).toFixed(1)))}</span>`}
            ${cve[CvesKeyEnum.IS_KEV] === true ? `<span class="badge badge-critical">${h.getEscaped(CvesTextEnum.KEV)}</span>` : ""}`;
    }

    #getFactsHtml(cve) {
        const h = this.#htmler;
        const epss = cve[CvesKeyEnum.EPSS];
        const epssText = epss === null || epss === undefined
            ? CvesTextEnum.NO_EPSS
            : this.#textFormatter.getFormatted(CvesTextEnum.EPSS_DETAIL, (Number(epss) * CvesFormatEnum.PERCENT).toFixed(2), (Number(cve[CvesKeyEnum.EPSS_PERCENTILE] ?? 0) * CvesFormatEnum.PERCENT).toFixed(0));
        const kevText = cve[CvesKeyEnum.IS_KEV] === true
            ? this.#textFormatter.getFormatted(CvesTextEnum.KEV_SINCE, cve[CvesKeyEnum.KEV_DATE_ADDED] || "?")
            : CvesTextEnum.NOT_KEV;
        const aliases = Array.isArray(cve[CvesKeyEnum.ALIASES]) ? cve[CvesKeyEnum.ALIASES] : [];
        const links = [
            [cve[CvesKeyEnum.SOURCE_URL], CvesTextEnum.LINK_SOURCE],
            [cve[CvesKeyEnum.OSV_URL], CvesTextEnum.LINK_OSV],
        ].filter(([url]) => url).map(([url, label]) => `<a href="${h.getEscaped(url)}" target="_blank" rel="noopener noreferrer">${h.getEscaped(label)}</a>`);
        const facts = [
            [CvesTextEnum.FACT_SOURCE, links.join(" · ")],
            [CvesTextEnum.FACT_OSV_ID, `<span class="mono">${h.getEscaped(cve[CvesKeyEnum.OSV_ID] ?? "")}</span>`],
            [CvesTextEnum.FACT_ALIASES, aliases.length ? `<span class="mono">${h.getEscaped(aliases.join(", "))}</span>` : ""],
            [CvesTextEnum.FACT_CVSS_VECTOR, cve[CvesKeyEnum.CVSS_VECTOR] ? `<span class="mono">${h.getEscaped(cve[CvesKeyEnum.CVSS_VECTOR])}</span>` : ""],
            [CvesTextEnum.FACT_EPSS, h.getEscaped(epssText)],
            [CvesTextEnum.FACT_KEV, h.getEscaped(kevText)],
            [CvesTextEnum.FACT_PUBLISHED_AT, h.getEscaped(cve[CvesKeyEnum.PUBLISHED_AT] ? this.#dateTimer.getUtcDateTime(cve[CvesKeyEnum.PUBLISHED_AT]) : "")],
            [CvesTextEnum.FACT_MODIFIED_AT, h.getEscaped(cve[CvesKeyEnum.MODIFIED_AT] ? this.#dateTimer.getUtcDateTime(cve[CvesKeyEnum.MODIFIED_AT]) : "")],
        ].filter(([, valueHtml]) => valueHtml);
        return facts.map(([label, valueHtml]) => `<dt>${h.getEscaped(label)}</dt><dd>${valueHtml}</dd>`).join("");
    }

    #getComponentsHtml(cve) {
        const h = this.#htmler;
        const components = Array.isArray(cve[CvesKeyEnum.COMPONENTS]) ? cve[CvesKeyEnum.COMPONENTS] : [];
        if (components.length === 0) return `<p class="muted">${h.getEscaped(CvesTextEnum.DETAIL_NOT_FOUND)}</p>`;
        return `<div class="table-wrap"><table class="table table-crud">
            <thead><tr>${[CvesTextEnum.COLUMN_AGENT, CvesTextEnum.COLUMN_PROJECT, CvesTextEnum.COLUMN_APPLICATION, CvesTextEnum.COLUMN_VERSION, CvesTextEnum.COLUMN_EXPOSED, CvesTextEnum.COLUMN_FIXED_IN]
                .map((column) => `<th>${h.getEscaped(column)}</th>`).join("")}</tr></thead>
            <tbody>${components.map((component) => {
                const isExposed = component[CvesKeyEnum.IS_EXPOSED] === true;
                const projectHash = this.#navigationView.getProjectDetailHash(String(component[CvesKeyEnum.PROJECT_UUID] ?? ""));
                return `<tr>
                    <td><span class="row-title">${h.getEscaped(component[CvesKeyEnum.HOST_NAME] || component[CvesKeyEnum.AGENT_NAME])}</span>
                        <div class="row-sub">${h.getEscaped(component[CvesKeyEnum.AGENT_NAME])}</div></td>
                    <td><a href="${h.getEscaped(projectHash)}">${h.getEscaped(component[CvesKeyEnum.PROJECT_NAME])}</a></td>
                    <td><strong>${h.getEscaped(component[CvesKeyEnum.PRODUCT])}</strong><div class="row-sub">${h.getEscaped([component[CvesKeyEnum.ORIGIN], component[CvesKeyEnum.NAME]].filter(Boolean).join(" "))}</div></td>
                    <td class="mono">${h.getEscaped(component[CvesKeyEnum.VERSION] ?? "")}</td>
                    <td><span class="badge ${isExposed ? "badge-warning" : "badge-debug"}">${h.getEscaped(isExposed ? CvesTextEnum.EXPOSED : CvesTextEnum.INTERNAL)}</span></td>
                    <td class="mono">${h.getEscaped(component[CvesKeyEnum.FIXED_VERSION] || CvesTextEnum.FIXED_UNKNOWN)}</td>
                </tr>`;
            }).join("")}</tbody>
        </table></div>`;
    }

    #getAffectedHtml(cve) {
        const h = this.#htmler;
        const affected = Array.isArray(cve[CvesKeyEnum.AFFECTED]) ? cve[CvesKeyEnum.AFFECTED] : [];
        if (affected.length === 0) return `<p class="muted">—</p>`;
        return `<div class="table-wrap"><table class="table">
            <thead><tr>${[CvesTextEnum.COLUMN_PRODUCT, CvesTextEnum.COLUMN_INTRODUCED, CvesTextEnum.COLUMN_FIXED_IN]
                .map((column) => `<th>${h.getEscaped(column)}</th>`).join("")}</tr></thead>
            <tbody>${affected.map((range) => `<tr>
                <td>${h.getEscaped(range[CvesKeyEnum.PRODUCT] ?? "")}</td>
                <td class="mono">${h.getEscaped(range[CvesKeyEnum.INTRODUCED] || "—")}</td>
                <td class="mono">${h.getEscaped(range[CvesKeyEnum.FIXED] || "—")}</td>
            </tr>`).join("")}</tbody>
        </table></div>`;
    }

    #getReferencesHtml(cve) {
        const h = this.#htmler;
        const references = Array.isArray(cve[CvesKeyEnum.REFERENCES]) ? cve[CvesKeyEnum.REFERENCES] : [];
        if (references.length === 0) return `<p class="muted">—</p>`;
        return `<ol class="cve-references">${references.map((reference) => {
            const referenceUrl = String(reference[CvesKeyEnum.URL] ?? "");
            // solo http(s) va al href (lo que ya estuviera en BD antes del filtro del backend): el resto, como texto
            const urlHtml = this.#isWebUrl(referenceUrl)
                ? `<a href="${h.getEscaped(referenceUrl)}" target="_blank" rel="noopener noreferrer">${h.getEscaped(referenceUrl)}</a>`
                : `<span class="mono">${h.getEscaped(referenceUrl)}</span>`;
            return `<li>
            <span class="muted mono">${h.getEscaped(reference[CvesKeyEnum.TYPE] ?? "")}</span>
            ${urlHtml}
        </li>`;
        }).join("")}</ol>`;
    }

    /**
     * @param {string} rawUrl
     * @returns {boolean} http o https con host
     */
    #isWebUrl(rawUrl) {
        if (!URL.canParse(rawUrl)) return false;
        const parsedUrl = new URL(rawUrl);
        return (parsedUrl.protocol === "http:" || parsedUrl.protocol === "https:") && parsedUrl.host !== "";
    }
}
