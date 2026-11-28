import { DateTimer } from "/js/Modules/Shared/Infrastructure/Components/DateTimer.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { NumberFormatter } from "/js/Modules/Shared/Infrastructure/Components/NumberFormatter.js";

import { EventSeverityEnum } from "/js/Modules/Events/Domain/Enums/EventSeverityEnum.js";
import { EventsTextEnum } from "/js/Modules/Events/Domain/Enums/EventsTextEnum.js";
import { EventsQueryParser } from "/js/Modules/Events/Domain/Services/EventsQueryParser.js";
import { HistogramScaler } from "/js/Modules/Events/Domain/Services/HistogramScaler.js";
import { TimeRangeResolver } from "/js/Modules/Events/Domain/Services/TimeRangeResolver.js";
import { EventsFiltersView } from "/js/Modules/Events/Infrastructure/Views/EventsFiltersView.js";

const ACTION_BUCKET = "bucket";
// EventSeverityEnum va de menos a mas grave: la leyenda, de mas a menos
const SEVERITIES_TOP_DOWN = Object.freeze(Object.values(EventSeverityEnum).reverse());
const HISTOGRAM_BOX = Object.freeze({ width: 960, height: 170, left: 40, right: 8, top: 10, bottom: 24 });
// etiquetas de los ejes: hueco entre el eje Y y su numero, ajuste vertical para centrarlo en su linea y altura del
// texto del eje X sobre el borde inferior
const Y_AXIS_LABEL_GAP = 6;
const Y_AXIS_LABEL_SHIFT = 3.5;
const X_AXIS_LABEL_BOTTOM = 7;

/**
 * Histograma del visor de eventos: barras apiladas por gravedad (HistogramScaler). Pasar por encima de una barra dice
 * su tramo y sus cuentas; pulsarla (o Enter) fija el rango a ese tramo, con el estado de EventsFiltersView. Una sola
 * instancia: guarda las referencias al DOM.
 */
export class EventsHistogramView {

    static #instance = null;

    #dateTimer;
    #htmler;
    #numberFormatter;
    #eventsQueryParser;
    #histogramScaler;
    #timeRangeResolver;
    #eventsFiltersView;
    #elements = {};

    constructor() {
        this.#dateTimer = DateTimer.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#numberFormatter = NumberFormatter.getInstance();
        this.#eventsQueryParser = EventsQueryParser.getInstance();
        this.#histogramScaler = HistogramScaler.getInstance();
        this.#timeRangeResolver = TimeRangeResolver.getInstance();
        this.#eventsFiltersView = EventsFiltersView.getInstance();
    }

    /**
     * @returns {EventsHistogramView}
     */
    static getInstance() {
        EventsHistogramView.#instance ??= new EventsHistogramView();
        return EventsHistogramView.#instance;
    }

    init() {
        this.#elements = {
            divEventsHistogram: document.getElementById("div-events-histogram"),
            pEventsHistogramInfo: document.getElementById("p-events-histogram-info"),
        };
        this.#elements.divEventsHistogram.addEventListener("click", (event) => this.#onClick(event));
        this.#elements.divEventsHistogram.addEventListener("mouseover", (event) => this.#onHistogramHover(event));
        this.#elements.divEventsHistogram.addEventListener("focusin", (event) => this.#onHistogramHover(event));
        this.#elements.divEventsHistogram.addEventListener("mouseleave", () => this.#renderHistogramInfo(EventsTextEnum.HISTOGRAM_HINT));
        this.#elements.divEventsHistogram.addEventListener("keydown", (event) => this.#onHistogramKeydown(event));
    }

    /**
     * @param {{bucketSeconds: number, buckets: Object[]}} histogram
     */
    renderHistogram(histogram) {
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

    #onClick(event) {
        const bar = event.target.closest(`[data-action="${ACTION_BUCKET}"]`);
        if (bar) this.#goToBucket(bar);
    }

    #goToBucket(bar) {
        this.#eventsFiltersView.goToState(this.#eventsQueryParser.getStateWith(this.#eventsFiltersView.getState(), { range: "", from: bar.dataset.from, to: bar.dataset.to }));
    }
}
