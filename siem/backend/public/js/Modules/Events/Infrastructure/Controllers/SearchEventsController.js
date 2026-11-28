import { HttpCodeEnum } from "/js/Modules/Shared/Domain/Enums/HttpCodeEnum.js";
import { ScreenEnum } from "/js/Modules/Shared/Domain/Enums/ScreenEnum.js";
import { SharedEventEnum } from "/js/Modules/Shared/Domain/Enums/SharedEventEnum.js";
import { SharedMessageEnum } from "/js/Modules/Shared/Domain/Enums/SharedMessageEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { SessionEventEnum } from "/js/Modules/Session/Domain/Enums/SessionEventEnum.js";

import { EventsMessageEnum } from "/js/Modules/Events/Domain/Enums/EventsMessageEnum.js";
import { EventsPaginationEnum } from "/js/Modules/Events/Domain/Enums/EventsPaginationEnum.js";
import { EventsRefreshEnum } from "/js/Modules/Events/Domain/Enums/EventsRefreshEnum.js";
import { EventsQueryParser } from "/js/Modules/Events/Domain/Services/EventsQueryParser.js";
import { TimeRangeResolver } from "/js/Modules/Events/Domain/Services/TimeRangeResolver.js";
import { GetEventsFacetsDto } from "/js/Modules/Events/Application/GetEventsFacets/GetEventsFacetsDto.js";
import { GetEventsFilterOptionsDto } from "/js/Modules/Events/Application/GetEventsFilterOptions/GetEventsFilterOptionsDto.js";
import { GetEventsHistogramDto } from "/js/Modules/Events/Application/GetEventsHistogram/GetEventsHistogramDto.js";
import { SearchEventsDto } from "/js/Modules/Events/Application/SearchEvents/SearchEventsDto.js";
import { GetEventsFacetsService } from "/js/Modules/Events/Application/GetEventsFacets/GetEventsFacetsService.js";
import { GetEventsFilterOptionsService } from "/js/Modules/Events/Application/GetEventsFilterOptions/GetEventsFilterOptionsService.js";
import { GetEventsHistogramService } from "/js/Modules/Events/Application/GetEventsHistogram/GetEventsHistogramService.js";
import { SearchEventsService } from "/js/Modules/Events/Application/SearchEvents/SearchEventsService.js";
import { EventsFacetsView } from "/js/Modules/Events/Infrastructure/Views/EventsFacetsView.js";
import { EventsFiltersView } from "/js/Modules/Events/Infrastructure/Views/EventsFiltersView.js";
import { EventsHistogramView } from "/js/Modules/Events/Infrastructure/Views/EventsHistogramView.js";
import { EventsTableView } from "/js/Modules/Events/Infrastructure/Views/EventsTableView.js";
import { EventsException } from "/js/Modules/Events/Domain/Exceptions/EventsException.js";

// estados de Promise.allSettled
const PROMISE_FULFILLED = "fulfilled";
const PROMISE_REJECTED = "rejected";

/**
 * Visor de eventos (#/events?...): todo su estado (texto, rango, filtros, pagina, refresco) sale del hash. Pide a la
 * vez la pagina de eventos, el histograma y las facetas con los mismos filtros; si una de las tres falla, las otras
 * dos se pintan igual y el fallo se ve en su hueco. Con un atajo de rango, from/to se recalculan en cada peticion
 * ("ultimas 24 h" avanza sola). Se repinta solo en la primera pagina y con rango relativo: mas alla, las filas se
 * moverian bajo el raton o el rango fijo no tendria nada nuevo.
 */
export class SearchEventsController {

    #dispatcher;
    #sessionStorer;
    #subscriber;
    #eventsQueryParser;
    #timeRangeResolver;
    #eventsFacetsView;
    #eventsFiltersView;
    #eventsHistogramView;
    #eventsTableView;
    // si el usuario cambia de filtros antes de que llegue la respuesta, la vieja no debe pisar a la nueva
    #lastRequestNumber = 0;
    // hash de la ultima consulta pedida: si se repite (auto-refresco) no se enseña el velo de carga
    #lastQueryHash = "";

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#sessionStorer = SessionStorer.getInstance();
        this.#subscriber = Subscriber.getInstance();
        this.#eventsQueryParser = EventsQueryParser.getInstance();
        this.#timeRangeResolver = TimeRangeResolver.getInstance();
        this.#eventsFacetsView = EventsFacetsView.getInstance();
        this.#eventsFiltersView = EventsFiltersView.getInstance();
        this.#eventsHistogramView = EventsHistogramView.getInstance();
        this.#eventsTableView = EventsTableView.getInstance();
    }

    /**
     * @returns {SearchEventsController}
     */
    static getInstance() {
        return new SearchEventsController();
    }

    init() {
        this.#subscriber.subscribe(SharedEventEnum.SCREEN_REQUESTED, (request) => {
            if (request.screen !== ScreenEnum.EVENTS) return;
            this.invoke({ query: request.query ?? {} });
        });
    }

    /**
     * @param {{query: Object}} request los parametros del hash
     */
    async invoke(request) {
        const requestNumber = ++this.#lastRequestNumber;
        const state = this.#eventsQueryParser.getState(request.query);
        const fromTo = this.#timeRangeResolver.getFromTo(state, new Date());
        this.#eventsFiltersView.renderState(state, fromTo);
        const queryHash = this.#eventsQueryParser.getHash(state);
        if (queryHash !== this.#lastQueryHash) this.#eventsTableView.renderLoading();
        this.#lastQueryHash = queryHash;

        const eventsFiltersPrimitives = {
            dashboardToken: this.#sessionStorer.getDashboardToken(),
            from: fromTo.from,
            to: fromTo.to,
            search: state.search,
            include: state.include,
            exclude: state.exclude,
        };
        // el catalogo de los desplegables no espera a las consultas de eventos (las facetas pueden tardar segundos)
        this.#renderFilterOptions(requestNumber, eventsFiltersPrimitives.dashboardToken);
        const [eventsResult, histogramResult, facetsResult] = await Promise.allSettled([
            SearchEventsService.getInstance().invoke(SearchEventsDto.fromPrimitives({ ...eventsFiltersPrimitives, page: state.page })),
            GetEventsHistogramService.getInstance().invoke(GetEventsHistogramDto.fromPrimitives(eventsFiltersPrimitives)),
            GetEventsFacetsService.getInstance().invoke(GetEventsFacetsDto.fromPrimitives(eventsFiltersPrimitives)),
        ]);
        if (requestNumber !== this.#lastRequestNumber) return;

        if ([eventsResult, histogramResult, facetsResult].some((settledResult) => this.#isUnauthorized(settledResult))) {
            this.#eventsTableView.renderLoaded();
            this.#lastQueryHash = "";
            this.#dispatcher.dispatch(SessionEventEnum.SESSION_EXPIRED);
            return;
        }

        if (eventsResult.status === PROMISE_FULFILLED) {
            this.#eventsTableView.renderEvents({
                events: eventsResult.value.getEvents(),
                page: eventsResult.value.getPage(),
                pageSize: eventsResult.value.getPageSize(),
                hasMore: eventsResult.value.hasMore(),
            });
            this.#eventsFiltersView.renderNamesOfEvents(eventsResult.value.getEvents());
        }
        else {
            this.#eventsTableView.renderErrors(this.#getErrors(eventsResult.reason, "events"));
        }

        if (histogramResult.status === PROMISE_FULFILLED) {
            this.#eventsHistogramView.renderHistogram({
                bucketSeconds: histogramResult.value.getBucketSeconds(),
                buckets: histogramResult.value.getBuckets(),
            });
        }
        else {
            this.#eventsHistogramView.renderHistogramErrors(this.#getErrors(histogramResult.reason, "histogram"));
        }

        if (facetsResult.status === PROMISE_FULFILLED) {
            this.#eventsFacetsView.renderFacets(facetsResult.value.getFacets());
            this.#eventsFiltersView.renderNamesOfFacets(facetsResult.value.getFacets());
        }
        else {
            this.#eventsFacetsView.renderFacetsErrors(this.#getErrors(facetsResult.reason, "facets"));
        }

        this.#dispatcher.dispatch(SharedEventEnum.SCREEN_RENDERED, {
            isAutoRefreshed: state.refresh !== EventsRefreshEnum.OFF && state.page === EventsPaginationEnum.FIRST_PAGE && state.range !== "",
            intervalSeconds: Number(state.refresh),
        });
    }

    /**
     * Catalogo de los desplegables Proyecto / Agente / Monitor. Si falla, se quedan con lo ultimo que hubo: los filtros
     * siguen funcionando por el hash (y un 401 lo cazan las otras tres peticiones).
     * @param {number} requestNumber
     * @param {string} dashboardToken
     */
    async #renderFilterOptions(requestNumber, dashboardToken) {
        try {
            const getEventsFilterOptionsResultDto = await GetEventsFilterOptionsService.getInstance().invoke(
                GetEventsFilterOptionsDto.fromPrimitives({ dashboardToken })
            );
            if (requestNumber !== this.#lastRequestNumber) return;
            this.#eventsFiltersView.renderFilterOptions(getEventsFilterOptionsResultDto.getFilterOptions());
        }
        catch (error) {
            if (error instanceof EventsException) return;
            console.error("SearchEventsController.invoke filter-options", error);
        }
    }

    #isUnauthorized(settledResult) {
        return settledResult.status === PROMISE_REJECTED && settledResult.reason instanceof EventsException
            && settledResult.reason.getCode() === HttpCodeEnum.UNAUTHORIZED;
    }

    #getErrors(error, part) {
        if (error instanceof EventsException) {
            return error.getErrors();
        }
        console.error(`SearchEventsController.invoke ${part}`, error);
        return [SharedMessageEnum.UNEXPECTED_ERROR];
    }
}
