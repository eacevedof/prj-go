package geteventshistogram

import (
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

// GetEventsHistogramService cuantos eventos hay por tramo de tiempo y gravedad, con los mismos filtros que la lista:
// las barras apiladas del visor. Sin rango, las ultimas 24 h. El ancho del tramo se ajusta a ~60 barras.
type GetEventsHistogramService struct {
    traits.ErrorStackTrait

    dateTimer                    *datetimer.DateTimer
    eventsSearchValidator        *services.EventsSearchValidator
    histogramBucketCalculator    *services.HistogramBucketCalculator
    eventsReaderSqliteRepository *repositories.EventsReaderSqliteRepository
}

func GetEventsHistogramServiceGetInstance() *GetEventsHistogramService {
    return &GetEventsHistogramService{
        dateTimer:                    datetimer.GetInstance(),
        eventsSearchValidator:        services.EventsSearchValidatorGetInstance(),
        histogramBucketCalculator:    services.HistogramBucketCalculatorGetInstance(),
        eventsReaderSqliteRepository: repositories.EventsReaderSqliteRepositoryGetInstance(),
    }
}

// Invoke error: *DashboardException (401), *FieldsException (400) o uno inesperado.
func (s *GetEventsHistogramService) Invoke(getEventsHistogramDto *GetEventsHistogramDto) (*GetEventsHistogramResultDto, error) {
    if !getEventsHistogramDto.IsDashboardAuthenticated() {
        return nil, dashboardexceptions.UnauthorizedInvalidToken()
    }
    eventsFilterEntity := entities.EventsFilterEntityFromPrimitives(getEventsHistogramDto.GetFilters())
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
    from := s.histogramBucketCalculator.GetFormatted(fromTime.Unix())
    to := s.histogramBucketCalculator.GetFormatted(toTime.Unix())
    bucketSeconds := s.histogramBucketCalculator.GetBucketSeconds(fromTime, toTime)

    rows, err := s.eventsReaderSqliteRepository.GetEventsCountByBucketAndSeverity(eventsFilterEntity.GetWithRange(from, to), bucketSeconds)
    if err != nil {
        return nil, err
    }
    return GetEventsHistogramResultDtoFromPrimitives(map[string]any{
        "from":          from,
        "to":            to,
        "bucketSeconds": bucketSeconds,
        "buckets":       s.getBuckets(rows, s.histogramBucketCalculator.GetBucketStarts(fromTime, toTime, bucketSeconds)),
    }), nil
}

// getBuckets todos los tramos del rango en orden; los que no traen filas quedan a cero.
func (s *GetEventsHistogramService) getBuckets(rows []map[string]any, bucketStarts []int64) []HistogramBucketPrimitives {
    bucketsByStart := map[int64]*HistogramBucketPrimitives{}
    buckets := make([]HistogramBucketPrimitives, len(bucketStarts))
    for i, bucketStart := range bucketStarts {
        buckets[i].BucketAt = s.histogramBucketCalculator.GetFormatted(bucketStart)
        bucketsByStart[bucketStart] = &buckets[i]
    }

    for _, row := range rows {
        bucket := bucketsByStart[int64(sharedservices.GetInt(row, enums.EventsKeyEnum.BUCKET_UNIX))]
        if bucket == nil {
            continue
        }
        eventsCount := sharedservices.GetInt(row, enums.EventsKeyEnum.EVENTS_COUNT)
        bucket.Total += eventsCount
        switch sharedservices.GetTrimmedString(row, enums.EventsKeyEnum.SEVERITY) {
        case enums.EventSeverityEnum.DEBUG:
            bucket.Debug += eventsCount
        case enums.EventSeverityEnum.INFO:
            bucket.Info += eventsCount
        case enums.EventSeverityEnum.WARNING:
            bucket.Warning += eventsCount
        case enums.EventSeverityEnum.ERROR:
            bucket.Error += eventsCount
        case enums.EventSeverityEnum.CRITICAL:
            bucket.Critical += eventsCount
        }
    }
    return buckets
}
