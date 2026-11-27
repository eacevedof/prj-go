import { IconEnum } from "/js/Modules/Shared/Domain/Enums/IconEnum.js";
import { DateTimer } from "/js/Modules/Shared/Infrastructure/Components/DateTimer.js";
import { Htmler } from "/js/Modules/Shared/Infrastructure/Components/Htmler.js";
import { NumberFormatter } from "/js/Modules/Shared/Infrastructure/Components/NumberFormatter.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";

import { DashboardKeyEnum } from "/js/Modules/Dashboard/Domain/Enums/DashboardKeyEnum.js";
import { DashboardTextEnum } from "/js/Modules/Dashboard/Domain/Enums/DashboardTextEnum.js";

const CSS_HIDDEN = "hidden";
// tono de cada tarjeta del servidor (clase tone-*: color de la pastilla, del estado y del icono)
const STAT_TONE_OK = "ok";
const STAT_TONE_INFO = "info";
const STAT_TONE_WARNING = "warning";
const STAT_TONE_ERROR = "error";
const STAT_TONE_DEBUG = "debug";
const STAT_TONE_PRIMARY = "primary";

/**
 * Portada: estado del servidor (tarjetas de cifras). Fechas en UTC. La tabla de proyectos es de Projects (ProjectsTableView).
 * Si falla un refresco se deja lo ultimo pintado y se muestra el error encima.
 * Una sola instancia: guarda las referencias al DOM.
 */
export class DashboardView {

    static #instance = null;

    #dateTimer;
    #htmler;
    #numberFormatter;
    #textFormatter;
    #elements = {};

    constructor() {
        this.#dateTimer = DateTimer.getInstance();
        this.#htmler = Htmler.getInstance();
        this.#numberFormatter = NumberFormatter.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
    }

    /**
     * @returns {DashboardView}
     */
    static getInstance() {
        DashboardView.#instance ??= new DashboardView();
        return DashboardView.#instance;
    }

    init() {
        this.#elements = {
            pDashboardErrors: document.getElementById("p-dashboard-errors"),
            divDashboardServer: document.getElementById("div-dashboard-server"),
        };
    }

    /**
     * @param {Object} server tal cual lo devuelve la API (claves snake_case)
     */
    renderServer(server) {
        this.renderErrors([]);
        this.#elements.divDashboardServer.innerHTML = this.#getServerHtml(server);
    }

    /**
     * @param {string[]} errors
     */
    renderErrors(errors) {
        this.#elements.pDashboardErrors.textContent = errors.join(" · ");
        this.#elements.pDashboardErrors.classList.toggle(CSS_HIDDEN, errors.length === 0);
    }

    /**
     * Tarjetas del servidor (como las de un admin tipo Oscar): etiqueta y pastilla de estado arriba, la cifra grande,
     * y abajo una linea de estado en el color del tono, un subtitulo y el icono en un cuadro teñido. Orden: lo que
     * pide accion primero (fallidos, pendientes), la version al final. La hora del servidor no va: esta en la barra.
     */
    #getServerHtml(server) {
        const failedBatches = Number(server.queue_failed_batches) || 0;
        const pendingBatches = Number(server.queue_pending_batches) || 0;
        const eventsTotal = Number(server.events_total) || 0;
        const retentionDays = this.#numberFormatter.getNumber(server.events_retention_days);
        const isWorkerOff = server.queue_worker_interval_seconds === 0;
        const stats = [
            {
                label: DashboardTextEnum.QUEUE_FAILED,
                value: this.#numberFormatter.getNumber(failedBatches),
                tone: failedBatches > 0 ? STAT_TONE_ERROR : STAT_TONE_OK,
                badge: failedBatches > 0 ? DashboardTextEnum.QUEUE_FAILED_BADGE_BAD : DashboardTextEnum.QUEUE_FAILED_BADGE_OK,
                status: failedBatches > 0 ? DashboardTextEnum.QUEUE_FAILED_STATUS_BAD : DashboardTextEnum.QUEUE_FAILED_STATUS_OK,
                sub: DashboardTextEnum.QUEUE_FAILED_SUB,
                icon: IconEnum.ALERT,
            },
            {
                label: DashboardTextEnum.QUEUE_PENDING,
                value: this.#numberFormatter.getNumber(pendingBatches),
                tone: pendingBatches > 0 ? STAT_TONE_WARNING : STAT_TONE_OK,
                badge: pendingBatches > 0 ? DashboardTextEnum.QUEUE_PENDING_BADGE_BUSY : DashboardTextEnum.QUEUE_PENDING_BADGE_OK,
                status: this.#textFormatter.getFormatted(DashboardTextEnum.QUEUE_PENDING_STATUS, this.#numberFormatter.getNumber(server.queue_pending_events)),
                sub: DashboardTextEnum.QUEUE_PENDING_SUB,
                icon: IconEnum.QUEUE,
            },
            {
                label: DashboardTextEnum.DB_SIZE,
                value: this.#numberFormatter.getBytes(server.db_size_bytes),
                tone: STAT_TONE_INFO,
                badge: DashboardTextEnum.DB_SIZE_BADGE,
                status: DashboardTextEnum.DB_SIZE_STATUS,
                sub: DashboardTextEnum.DB_SIZE_SUB,
                icon: IconEnum.DATABASE,
            },
            {
                label: DashboardTextEnum.EVENTS_TOTAL,
                value: this.#numberFormatter.getNumber(eventsTotal),
                tone: eventsTotal > 0 ? STAT_TONE_PRIMARY : STAT_TONE_DEBUG,
                badge: eventsTotal > 0 ? DashboardTextEnum.EVENTS_TOTAL_BADGE : DashboardTextEnum.EVENTS_TOTAL_BADGE_EMPTY,
                status: DashboardTextEnum.EVENTS_TOTAL_STATUS,
                sub: DashboardTextEnum.EVENTS_TOTAL_SUB,
                icon: IconEnum.EVENTS,
            },
            {
                label: DashboardTextEnum.EVENTS_RETENTION,
                value: this.#textFormatter.getFormatted(DashboardTextEnum.RETENTION_DAYS, retentionDays),
                tone: STAT_TONE_INFO,
                badge: DashboardTextEnum.EVENTS_RETENTION_BADGE,
                status: DashboardTextEnum.EVENTS_RETENTION_STATUS,
                sub: this.#textFormatter.getFormatted(DashboardTextEnum.EVENTS_RETENTION_SUB, retentionDays),
                icon: IconEnum.CALENDAR,
            },
            {
                label: DashboardTextEnum.QUEUE_WORKER,
                value: isWorkerOff
                    ? DashboardTextEnum.WORKER_OFF
                    : this.#textFormatter.getFormatted(DashboardTextEnum.WORKER_EVERY, this.#numberFormatter.getNumber(server.queue_worker_interval_seconds)),
                tone: isWorkerOff ? STAT_TONE_ERROR : STAT_TONE_OK,
                badge: isWorkerOff ? DashboardTextEnum.QUEUE_WORKER_BADGE_OFF : DashboardTextEnum.QUEUE_WORKER_BADGE_ON,
                status: isWorkerOff ? DashboardTextEnum.QUEUE_WORKER_STATUS_OFF : DashboardTextEnum.QUEUE_WORKER_STATUS_ON,
                sub: isWorkerOff ? DashboardTextEnum.QUEUE_WORKER_SUB_OFF : DashboardTextEnum.QUEUE_WORKER_SUB_ON,
                icon: IconEnum.WORKER,
            },
            {
                label: DashboardTextEnum.SERVER_VERSION,
                value: String(server[DashboardKeyEnum.APP_VERSION] ?? ""),
                tone: STAT_TONE_PRIMARY,
                badge: String(server[DashboardKeyEnum.APP_ENV] ?? ""),
                status: this.#textFormatter.getFormatted(DashboardTextEnum.SERVER_VERSION_STATUS, this.#dateTimer.getDuration(server.uptime_seconds)),
                sub: this.#textFormatter.getFormatted(DashboardTextEnum.SERVER_VERSION_SUB, this.#dateTimer.getUtcDateTime(server.started_at)),
                icon: IconEnum.TAG,
            },
        ];
        return `<div class="stats">${stats.map((stat) => this.#getStatHtml(stat)).join("")}</div>`;
    }

    /**
     * @param {{label: string, value: string, tone: string, badge: string, status: string, sub: string, icon: string}} stat
     */
    #getStatHtml(stat) {
        const h = this.#htmler;
        return `
            <div class="stat tone-${h.getEscaped(stat.tone)}">
                <div class="stat-head">
                    <span class="stat-label">${h.getEscaped(stat.label)}</span>
                    ${stat.badge ? `<span class="stat-badge">${h.getEscaped(stat.badge)}</span>` : ""}
                </div>
                <div class="stat-value">${h.getEscaped(stat.value)}</div>
                <div class="stat-foot">
                    <div>
                        <div class="stat-status">${h.getEscaped(stat.status)}</div>
                        <div class="stat-sub">${h.getEscaped(stat.sub)}</div>
                    </div>
                    <span class="stat-icon"><svg class="icon" aria-hidden="true"><use href="#${h.getEscaped(stat.icon)}"/></svg></span>
                </div>
            </div>`;
    }
}
