package controllers

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/infrastructure/components/httprequester"
    "siem-backend/src/modules/shared/infrastructure/components/httpresponder"
    sharedcontrollers "siem-backend/src/modules/shared/infrastructure/controllers"

    "siem-backend/src/modules/events/domain/enums"
    "siem-backend/src/modules/events/application/geteventsfacets"
    "siem-backend/src/modules/events/application/geteventsfilteroptions"
    "siem-backend/src/modules/events/application/geteventshistogram"
    "siem-backend/src/modules/events/application/searchevents"
)

// Los tres controllers REST de busqueda del visor de eventos (Bearer del dashboard) comparten los mismos parametros:
//   from, to (rango UTC sobre occurred_at) · search (texto en el mensaje)
//   project_uuid, agent_uuid, monitor_uuid, severity, event_type, source_type, source_name -> incluir (con coma)
//   not_<campo>                                                                            -> excluir
// El cuarto, filter-options, da el catalogo de los desplegables Proyecto / Agente / Monitor.

// eventsFilterQueryTrait lo embeben los tres controllers de busqueda: leen los mismos parametros de filtro.
type eventsFilterQueryTrait struct{}

// getFilterPrimitives los parametros de filtro de la query tal cual (clave de la API -> valor).
func (t eventsFilterQueryTrait) getFilterPrimitives(httpRequester *httprequester.HttpRequester) map[string]any {
    filters := map[string]any{
        enums.EventsKeyEnum.FROM:   httpRequester.GetGetString(enums.EventsKeyEnum.FROM),
        enums.EventsKeyEnum.TO:     httpRequester.GetGetString(enums.EventsKeyEnum.TO),
        enums.EventsKeyEnum.SEARCH: httpRequester.GetGetString(enums.EventsKeyEnum.SEARCH),
    }
    for _, field := range enums.EventsFilterFieldEnum.VALUES {
        filters[field] = httpRequester.GetGetString(field)
        filters[enums.EventsFilterFieldEnum.NOT_PREFIX+field] = httpRequester.GetGetString(enums.EventsFilterFieldEnum.NOT_PREFIX + field)
    }
    return filters
}

// SearchEventsRestController GET /api/v1/events?<filtros>&page=&page_size=  -> {events, page, page_size, has_more}
type SearchEventsRestController struct {
    sharedcontrollers.AbstractRestController
    eventsFilterQueryTrait
}

func SearchEventsRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *SearchEventsRestController {
    return &SearchEventsRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *SearchEventsRestController) Invoke() *httpresponder.HttpResponder {
    dashboardAuthPrimitives, err := c.GetDashboardAuthOrFail()
    if err != nil {
        return c.RespondError(err, "SearchEventsRestController.Invoke")
    }
    httpRequester := c.GetHttpRequester()
    searchEventsResultDto, err := searchevents.SearchEventsServiceGetInstance().Invoke(
        searchevents.SearchEventsDtoFromPrimitives(sharedservices.MergePrimitives(
            httpRequester.GetMetadata(),
            dashboardAuthPrimitives,
            map[string]any{
                "filters":  c.getFilterPrimitives(httpRequester),
                "page":     httpRequester.GetGetString(enums.EventsKeyEnum.PAGE),
                "pageSize": httpRequester.GetGetString(enums.EventsKeyEnum.PAGE_SIZE),
            },
        )),
    )
    if err != nil {
        return c.RespondError(err, "SearchEventsRestController.Invoke")
    }
    return c.RespondOk(searchEventsResultDto.ToArray())
}

// GetEventsHistogramRestController GET /api/v1/events/histogram?<filtros>
// -> {from, to, bucket_seconds, buckets: [{bucket_at, total, debug, info, warning, error, critical}]}
type GetEventsHistogramRestController struct {
    sharedcontrollers.AbstractRestController
    eventsFilterQueryTrait
}

func GetEventsHistogramRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *GetEventsHistogramRestController {
    return &GetEventsHistogramRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *GetEventsHistogramRestController) Invoke() *httpresponder.HttpResponder {
    dashboardAuthPrimitives, err := c.GetDashboardAuthOrFail()
    if err != nil {
        return c.RespondError(err, "GetEventsHistogramRestController.Invoke")
    }
    httpRequester := c.GetHttpRequester()
    getEventsHistogramResultDto, err := geteventshistogram.GetEventsHistogramServiceGetInstance().Invoke(
        geteventshistogram.GetEventsHistogramDtoFromPrimitives(sharedservices.MergePrimitives(
            httpRequester.GetMetadata(), dashboardAuthPrimitives, map[string]any{"filters": c.getFilterPrimitives(httpRequester)},
        )),
    )
    if err != nil {
        return c.RespondError(err, "GetEventsHistogramRestController.Invoke")
    }
    return c.RespondOk(getEventsHistogramResultDto.ToArray())
}

// GetEventsFacetsRestController GET /api/v1/events/facets?<filtros>
// -> {facets: {<campo>: [{value, filter_field, filter_value, count}]}}
type GetEventsFacetsRestController struct {
    sharedcontrollers.AbstractRestController
    eventsFilterQueryTrait
}

func GetEventsFacetsRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *GetEventsFacetsRestController {
    return &GetEventsFacetsRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *GetEventsFacetsRestController) Invoke() *httpresponder.HttpResponder {
    dashboardAuthPrimitives, err := c.GetDashboardAuthOrFail()
    if err != nil {
        return c.RespondError(err, "GetEventsFacetsRestController.Invoke")
    }
    httpRequester := c.GetHttpRequester()
    getEventsFacetsResultDto, err := geteventsfacets.GetEventsFacetsServiceGetInstance().Invoke(
        geteventsfacets.GetEventsFacetsDtoFromPrimitives(sharedservices.MergePrimitives(
            httpRequester.GetMetadata(), dashboardAuthPrimitives, map[string]any{"filters": c.getFilterPrimitives(httpRequester)},
        )),
    )
    if err != nil {
        return c.RespondError(err, "GetEventsFacetsRestController.Invoke")
    }
    return c.RespondOk(getEventsFacetsResultDto.ToArray())
}

// GetEventsFilterOptionsRestController GET /api/v1/events/filter-options
// -> {projects: [{project_uuid, project_name}], agents: [{agent_uuid, agent_name, project_uuid}],
//     monitors: [{monitor_uuid, monitor_name, monitor_type, project_uuid, agent_uuid}]}
type GetEventsFilterOptionsRestController struct {
    sharedcontrollers.AbstractRestController
}

func GetEventsFilterOptionsRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *GetEventsFilterOptionsRestController {
    return &GetEventsFilterOptionsRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *GetEventsFilterOptionsRestController) Invoke() *httpresponder.HttpResponder {
    dashboardAuthPrimitives, err := c.GetDashboardAuthOrFail()
    if err != nil {
        return c.RespondError(err, "GetEventsFilterOptionsRestController.Invoke")
    }
    getEventsFilterOptionsResultDto, err := geteventsfilteroptions.GetEventsFilterOptionsServiceGetInstance().Invoke(
        geteventsfilteroptions.GetEventsFilterOptionsDtoFromPrimitives(sharedservices.MergePrimitives(
            c.GetHttpRequester().GetMetadata(), dashboardAuthPrimitives,
        )),
    )
    if err != nil {
        return c.RespondError(err, "GetEventsFilterOptionsRestController.Invoke")
    }
    return c.RespondOk(getEventsFilterOptionsResultDto.ToArray())
}
