package geteventsfacets

import (
    "cmp"
    "slices"

    "siem-backend/src/core/config"

    sharedenums "siem-backend/src/modules/shared/domain/enums"
    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/infrastructure/components/datetimer"
    "siem-backend/src/modules/shared/infrastructure/traits"
    sharedexceptions "siem-backend/src/modules/shared/infrastructure/exceptions"

    dashboardexceptions "siem-backend/src/modules/dashboard/domain/exceptions"

    "siem-backend/src/modules/events/domain/enums"
    "siem-backend/src/modules/events/domain/entities"
    "siem-backend/src/modules/events/domain/services"
    "siem-backend/src/modules/events/infrastructure/repositories"
)

// GetEventsFacetsService por cada campo del panel lateral del visor (gravedad, tipo, fuente, agente, proyecto), sus
// valores mas repetidos con su recuento, con los mismos filtros que la lista. Sin rango, las ultimas 24 h (como el
// histograma: contar sobre toda la tabla en cada refresco no escala).
type GetEventsFacetsService struct {
    traits.ErrorStackTrait

    dateTimer                    *datetimer.DateTimer
    eventsSearchValidator        *services.EventsSearchValidator
    histogramBucketCalculator    *services.HistogramBucketCalculator
    eventsReaderSqliteRepository *repositories.EventsReaderSqliteRepository
}

func GetEventsFacetsServiceGetInstance() *GetEventsFacetsService {
    return &GetEventsFacetsService{
        dateTimer:                    datetimer.GetInstance(),
        eventsSearchValidator:        services.EventsSearchValidatorGetInstance(),
        histogramBucketCalculator:    services.HistogramBucketCalculatorGetInstance(),
        eventsReaderSqliteRepository: repositories.EventsReaderSqliteRepositoryGetInstance(),
    }
}

// Invoke error: *DashboardException (401), *FieldsException (400) o uno inesperado.
func (s *GetEventsFacetsService) Invoke(getEventsFacetsDto *GetEventsFacetsDto) (*GetEventsFacetsResultDto, error) {
    if !getEventsFacetsDto.IsDashboardAuthenticated() {
        return nil, dashboardexceptions.UnauthorizedInvalidToken()
    }
    eventsFilterEntity := entities.EventsFilterEntityFromPrimitives(getEventsFacetsDto.GetFilters())
    if errors := s.eventsSearchValidator.GetFilterErrors(eventsFilterEntity); len(errors) > 0 {
        return nil, sharedexceptions.FieldsExceptionBadRequestCustom(
            s.GetErrorStackMessage(config.Tr(sharedenums.SharedMessageEnum.FIELDS_VALIDATION_ERRORS), errors),
        )
    }

    fromTime, toTime, err := s.histogramBucketCalculator.GetRange(
        eventsFilterEntity.GetFrom(), eventsFilterEntity.GetTo(), s.dateTimer.GetNowDtIntoTargetTz(),
    )
    if err != nil {
        return nil, err
    }
    rangedEventsFilterEntity := eventsFilterEntity.GetWithRange(
        s.histogramBucketCalculator.GetFormatted(fromTime.Unix()), s.histogramBucketCalculator.GetFormatted(toTime.Unix()),
    )

    facetRows, err := s.eventsReaderSqliteRepository.GetTopValuesOfFacetFields(
        rangedEventsFilterEntity, enums.EventsFacetFieldEnum.VALUES, enums.EventsFacetFieldEnum.TOP,
    )
    if err != nil {
        return nil, err
    }
    // todas las facetas salen en la respuesta, aunque no tengan valores en el rango
    facets := map[string][]FacetValuePrimitives{}
    for _, facetField := range enums.EventsFacetFieldEnum.VALUES {
        facets[facetField] = []FacetValuePrimitives{}
    }
    for _, facetRow := range facetRows {
        facetField := sharedservices.GetTrimmedString(facetRow, enums.EventsKeyEnum.FACET_FIELD)
        facets[facetField] = append(facets[facetField], FacetValuePrimitives{
            Value:       sharedservices.GetTrimmedString(facetRow, enums.EventsKeyEnum.FACET_VALUE),
            FilterField: enums.FilterFieldByFacetField[facetField],
            FilterValue: sharedservices.GetTrimmedString(facetRow, enums.EventsKeyEnum.FILTER_VALUE),
            Count:       sharedservices.GetInt(facetRow, enums.EventsKeyEnum.EVENTS_COUNT),
        })
    }
    // cada faceta como la ordenaba su GROUP BY: mas eventos primero y, a igualdad, por valor
    for _, facetValues := range facets {
        slices.SortStableFunc(facetValues, func(a, b FacetValuePrimitives) int {
            if a.Count != b.Count {
                return cmp.Compare(b.Count, a.Count)
            }
            return cmp.Compare(a.Value, b.Value)
        })
    }
    return GetEventsFacetsResultDtoFromPrimitives(map[string]any{"facets": facets}), nil
}
