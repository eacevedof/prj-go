package checkcves

import (
    "sync"

    "siem-backend/src/core/config"

    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/infrastructure/components/datetimer"

    "siem-backend/src/modules/cves/domain/enums"
    "siem-backend/src/modules/cves/domain/entities"
    "siem-backend/src/modules/cves/domain/services"
    "siem-backend/src/modules/cves/infrastructure/repositories"
)

// productVersion un producto+version distinto del inventario y como se pregunta por el.
type productVersion struct {
    product       string
    version       string
    osvPackage    string
    endOfLifeSlug string
    isSupported   bool
    vulnRefs      []entities.OsvVulnRefPrimitives
    isOsvChecked  bool
    lastError     string
}

// knownVulnerability lo que hace falta de una vulnerabilidad guardada para enlazarla a un producto+version.
type knownVulnerability struct {
    id       int
    affected []entities.CveAffectedRangePrimitives
}

// CheckCvesService la pasada de CVE (worker de la API cada APP_CVE_CHECK_INTERVAL_SECONDS y ./console cve-check):
//  1. borra del inventario lo que el agente ya no confirma (STALE_COMPONENT_SECONDS).
//  2. cada producto+version distinto: si tiene paquete en OSV Bitnami (CveProductSourceEnum), sus vulnerabilidades
//     (querybatch); el detalle de cada una solo se pide si es nueva o ha cambiado su modified.
//  3. que vulnerabilidades afectan a cada producto+version y en que version se arreglan.
//  4. EPSS de todos los CVE guardados, la lista KEV de CISA (una descarga por pasada) y el soporte de la rama en
//     endoflife.date.
//
// Un fallo de red no para la pasada: se apunta en errors (y en last_error de su producto+version) y lo ya guardado de
// ese producto se mantiene. Solo devuelve error si falla la BD.
type CheckCvesService struct {
    dateTimer                             *datetimer.DateTimer
    infraComponentsReaderSqliteRepository *repositories.InfraComponentsReaderSqliteRepository
    infraComponentsWriterSqliteRepository *repositories.InfraComponentsWriterSqliteRepository
    cvesReaderSqliteRepository            *repositories.CvesReaderSqliteRepository
    cvesWriterSqliteRepository            *repositories.CvesWriterSqliteRepository
    cveSourcesReaderHttpRepository        *repositories.CveSourcesReaderHttpRepository
    osvVulnerabilityParser                *services.OsvVulnerabilityParser
    endOfLifeResolver                     *services.EndOfLifeResolver

    now                   string
    today                 string
    productVersions       []*productVersion
    knownVulnerabilities  map[string]knownVulnerability
    // un slug de endoflife.date que ya ha fallado en esta pasada no se vuelve a pedir (cada fallo es una espera de
    // hasta el timeout HTTP)
    endOfLifeErrorsBySlug map[string]string
    fetchedDetails        int
    errors                []string
}

func CheckCvesServiceGetInstance() *CheckCvesService {
    return &CheckCvesService{
        dateTimer:                             datetimer.GetInstance(),
        infraComponentsReaderSqliteRepository: repositories.InfraComponentsReaderSqliteRepositoryGetInstance(),
        infraComponentsWriterSqliteRepository: repositories.InfraComponentsWriterSqliteRepositoryGetInstance(),
        cvesReaderSqliteRepository:            repositories.CvesReaderSqliteRepositoryGetInstance(),
        cvesWriterSqliteRepository:            repositories.CvesWriterSqliteRepositoryGetInstance(),
        cveSourcesReaderHttpRepository:        repositories.CveSourcesReaderHttpRepositoryGetInstance(),
        osvVulnerabilityParser:                services.OsvVulnerabilityParserGetInstance(),
        endOfLifeResolver:                     services.EndOfLifeResolverGetInstance(),
        knownVulnerabilities:                  map[string]knownVulnerability{},
        endOfLifeErrorsBySlug:                 map[string]string{},
        errors:                                []string{},
    }
}

// Invoke error: solo uno inesperado de la BD.
func (s *CheckCvesService) Invoke(checkCvesDto *CheckCvesDto) (*CheckCvesResultDto, error) {
    s.now = s.dateTimer.GetNowDtIntoTargetTz()
    s.today = s.dateTimer.GetNowOnlyDateIntoTargetTz()
    deletedStaleComponents, err := s.infraComponentsWriterSqliteRepository.DeleteComponentsNotSeenSince(
        s.dateTimer.GetNowDtMinusSeconds(enums.CvesLimitEnum.STALE_COMPONENT_SECONDS),
    )
    if err != nil {
        return nil, err
    }
    if err := s.loadProductVersions(); err != nil {
        return nil, err
    }
    s.loadOsvVulnRefs()
    if err := s.loadKnownVulnerabilities(); err != nil {
        return nil, err
    }
    affectedProductVersions, vulnerabilities, err := s.saveMatches()
    if err != nil {
        return nil, err
    }
    eolProductVersions, err := s.saveChecks()
    if err != nil {
        return nil, err
    }
    if err := s.cvesWriterSqliteRepository.DeleteUnusedChecksAndVulnerabilities(); err != nil {
        return nil, err
    }
    if err := s.updateEpss(); err != nil {
        return nil, err
    }
    if err := s.updateKev(); err != nil {
        return nil, err
    }
    // lo que dice la BD: si la lista KEV no se ha podido bajar, siguen marcadas las de la pasada anterior (y el fallo
    // va en errors), no 0
    kevVulnerabilities, err := s.cvesReaderSqliteRepository.GetKevCveIdsCount()
    if err != nil {
        return nil, err
    }

    supportedProductVersions := 0
    for _, currentProductVersion := range s.productVersions {
        if currentProductVersion.isSupported {
            supportedProductVersions++
        }
    }
    return CheckCvesResultDtoFromPrimitives(map[string]any{
        "productVersions":          len(s.productVersions),
        "supportedProductVersions": supportedProductVersions,
        "affectedProductVersions":  affectedProductVersions,
        "vulnerabilities":          vulnerabilities,
        "fetchedDetails":           s.fetchedDetails,
        "kevVulnerabilities":       kevVulnerabilities,
        "eolProductVersions":       eolProductVersions,
        "deletedStaleComponents":   deletedStaleComponents,
        "errors":                   s.errors,
    }), nil
}

func (s *CheckCvesService) loadProductVersions() error {
    productVersionRows, err := s.infraComponentsReaderSqliteRepository.GetDistinctProductVersions()
    if err != nil {
        return err
    }
    s.productVersions = []*productVersion{}
    for _, productVersionRow := range productVersionRows {
        product := sharedservices.GetTrimmedString(productVersionRow, enums.CvesKeyEnum.PRODUCT)
        productSource, isSupported := enums.CveProductSourceEnum[product]
        s.productVersions = append(s.productVersions, &productVersion{
            product:       product,
            version:       sharedservices.GetTrimmedString(productVersionRow, enums.CvesKeyEnum.VERSION),
            osvPackage:    productSource.OsvPackage,
            endOfLifeSlug: productSource.EndOfLifeSlug,
            isSupported:   isSupported,
            vulnRefs:      []entities.OsvVulnRefPrimitives{},
        })
    }
    return nil
}

// loadOsvVulnRefs querybatch en lotes de OSV_BATCH_SIZE; un lote que falla deja sus productos sin consultar (se
// mantiene lo que hubiera).
func (s *CheckCvesService) loadOsvVulnRefs() {
    supportedProductVersions := []*productVersion{}
    for _, currentProductVersion := range s.productVersions {
        if currentProductVersion.isSupported {
            supportedProductVersions = append(supportedProductVersions, currentProductVersion)
        }
    }
    for start := 0; start < len(supportedProductVersions); start += enums.CvesLimitEnum.OSV_BATCH_SIZE {
        chunk := supportedProductVersions[start:min(start+enums.CvesLimitEnum.OSV_BATCH_SIZE, len(supportedProductVersions))]
        osvQueries := make([]entities.OsvQueryPrimitives, 0, len(chunk))
        for _, currentProductVersion := range chunk {
            osvQueries = append(osvQueries, entities.OsvQueryPrimitives{OsvPackage: currentProductVersion.osvPackage, Version: currentProductVersion.version})
        }
        vulnRefsByQuery, err := s.cveSourcesReaderHttpRepository.GetOsvVulnRefs(osvQueries)
        if err != nil {
            message := config.Tr(enums.CvesMessageEnum.OSV_QUERY_FAILED_X, err.Error())
            s.errors = append(s.errors, message)
            for _, currentProductVersion := range chunk {
                currentProductVersion.lastError = message
            }
            continue
        }
        for index, currentProductVersion := range chunk {
            currentProductVersion.vulnRefs = vulnRefsByQuery[index]
            currentProductVersion.isOsvChecked = true
        }
    }
}

// loadKnownVulnerabilities el id y los tramos afectados de cada vulnerabilidad encontrada: las nuevas o cambiadas se
// piden a OSV (varias a la vez) y se guardan; el resto se leen de la BD.
func (s *CheckCvesService) loadKnownVulnerabilities() error {
    modifiedAtByOsvId, err := s.cvesReaderSqliteRepository.GetModifiedAtByOsvId()
    if err != nil {
        return err
    }

    osvIdsToFetch := []string{}
    osvIdsToRead := []string{}
    isSeen := map[string]bool{}
    for _, currentProductVersion := range s.productVersions {
        for _, vulnRef := range currentProductVersion.vulnRefs {
            if isSeen[vulnRef.Id] {
                continue
            }
            isSeen[vulnRef.Id] = true
            storedModifiedAt, isStored := modifiedAtByOsvId[vulnRef.Id]
            if isStored && storedModifiedAt != "" && storedModifiedAt == s.osvVulnerabilityParser.GetDateTime(vulnRef.Modified) {
                osvIdsToRead = append(osvIdsToRead, vulnRef.Id)
                continue
            }
            osvIdsToFetch = append(osvIdsToFetch, vulnRef.Id)
        }
    }

    for osvId, osvDetail := range s.getOsvDetails(osvIdsToFetch) {
        cveVulnerabilityPrimitives := s.osvVulnerabilityParser.GetVulnerabilityPrimitives(osvDetail)
        if cveVulnerabilityPrimitives.OsvId == "" {
            cveVulnerabilityPrimitives.OsvId = osvId
        }
        vulnerabilityId, err := s.cvesWriterSqliteRepository.UpsertVulnerability(cveVulnerabilityPrimitives, s.now)
        if err != nil {
            return err
        }
        s.knownVulnerabilities[osvId] = knownVulnerability{id: vulnerabilityId, affected: cveVulnerabilityPrimitives.Affected}
        s.fetchedDetails++
    }

    // las que no se han podido pedir pero ya estaban guardadas tambien valen
    for osvId := range modifiedAtByOsvId {
        if _, isKnown := s.knownVulnerabilities[osvId]; !isKnown && isSeen[osvId] {
            osvIdsToRead = append(osvIdsToRead, osvId)
        }
    }
    for _, osvId := range osvIdsToRead {
        if _, isKnown := s.knownVulnerabilities[osvId]; isKnown {
            continue
        }
        storedVulnerability, err := s.cvesReaderSqliteRepository.GetVulnerabilityByOsvId(osvId)
        if err != nil {
            return err
        }
        if storedVulnerability == nil {
            continue
        }
        s.knownVulnerabilities[osvId] = knownVulnerability{id: storedVulnerability.Id, affected: storedVulnerability.Affected}
    }
    return nil
}

// getOsvDetails el detalle de cada id, OSV_DETAIL_WORKERS a la vez. Los que fallan se apuntan en errors y no vuelven.
func (s *CheckCvesService) getOsvDetails(osvIds []string) map[string]map[string]any {
    detailsByOsvId := map[string]map[string]any{}
    var mutex sync.Mutex
    var waitGroup sync.WaitGroup
    pendingOsvIds := make(chan string)
    for range enums.CvesLimitEnum.OSV_DETAIL_WORKERS {
        waitGroup.Add(1)
        go func() {
            defer waitGroup.Done()
            for osvId := range pendingOsvIds {
                osvDetail, err := s.cveSourcesReaderHttpRepository.GetOsvVulnerability(osvId)
                mutex.Lock()
                if err != nil {
                    s.errors = append(s.errors, config.Tr(enums.CvesMessageEnum.OSV_DETAIL_FAILED_X_X, osvId, err.Error()))
                }
                if err == nil {
                    detailsByOsvId[osvId] = osvDetail
                }
                mutex.Unlock()
            }
        }()
    }
    for _, osvId := range osvIds {
        pendingOsvIds <- osvId
    }
    close(pendingOsvIds)
    waitGroup.Wait()
    return detailsByOsvId
}

// saveMatches las vulnerabilidades de cada producto+version consultado, con su version de arreglo. Los no soportados
// se quedan sin ninguna; los que no se han podido consultar, como estaban.
func (s *CheckCvesService) saveMatches() (int, int, error) {
    affectedProductVersions := 0
    matchedOsvIds := map[string]bool{}
    for _, currentProductVersion := range s.productVersions {
        if currentProductVersion.isSupported && !currentProductVersion.isOsvChecked {
            continue
        }
        cveMatchesPrimitives := []entities.CveMatchPrimitives{}
        for _, vulnRef := range currentProductVersion.vulnRefs {
            knownVulnerability, isKnown := s.knownVulnerabilities[vulnRef.Id]
            if !isKnown {
                continue
            }
            cveMatchesPrimitives = append(cveMatchesPrimitives, entities.CveMatchPrimitives{
                VulnerabilityId: knownVulnerability.id,
                FixedVersion: s.osvVulnerabilityParser.GetFixedVersion(
                    knownVulnerability.affected, currentProductVersion.osvPackage, currentProductVersion.version,
                ),
            })
            matchedOsvIds[vulnRef.Id] = true
        }
        if err := s.cvesWriterSqliteRepository.ReplaceMatches(currentProductVersion.product, currentProductVersion.version, cveMatchesPrimitives, s.now); err != nil {
            return 0, 0, err
        }
        if len(cveMatchesPrimitives) > 0 {
            affectedProductVersions++
        }
    }
    return affectedProductVersions, len(matchedOsvIds), nil
}

// saveChecks una fila por producto+version, con el soporte de su rama (endoflife.date, cacheado por ciclo en la pasada).
// Si OSV o endoflife.date han fallado para ese producto+version (lastError), el writer no avanza su checked_at.
func (s *CheckCvesService) saveChecks() (int, error) {
    statusByCycle := map[string]entities.EndOfLifeStatusPrimitives{}
    eolProductVersions := 0
    for _, currentProductVersion := range s.productVersions {
        endOfLifeStatus := entities.EndOfLifeStatusPrimitives{}
        if currentProductVersion.isSupported && currentProductVersion.endOfLifeSlug != "" {
            endOfLifeStatus = s.getEndOfLifeStatus(currentProductVersion, statusByCycle)
        }
        if endOfLifeStatus.IsEol != nil && *endOfLifeStatus.IsEol {
            eolProductVersions++
        }
        _, err := s.cvesWriterSqliteRepository.UpsertCheck(entities.CveCheckPrimitives{
            Product:       currentProductVersion.product,
            Version:       currentProductVersion.version,
            OsvPackage:    currentProductVersion.osvPackage,
            IsSupported:   currentProductVersion.isSupported,
            IsEol:         endOfLifeStatus.IsEol,
            EolDate:       endOfLifeStatus.EolDate,
            LatestVersion: endOfLifeStatus.LatestVersion,
            CheckedAt:     s.now,
            LastError:     currentProductVersion.lastError,
        })
        if err != nil {
            return 0, err
        }
    }
    return eolProductVersions, nil
}

// getEndOfLifeStatus del ciclo mas concreto que exista (8.2 y, si no, 8); sin ninguno, no se sabe. Si endoflife.date ya
// ha fallado con ese slug en la pasada, no se pregunta otra vez: se apunta el mismo fallo.
func (s *CheckCvesService) getEndOfLifeStatus(currentProductVersion *productVersion, statusByCycle map[string]entities.EndOfLifeStatusPrimitives) entities.EndOfLifeStatusPrimitives {
    if endOfLifeError, hasFailed := s.endOfLifeErrorsBySlug[currentProductVersion.endOfLifeSlug]; hasFailed {
        if currentProductVersion.lastError == "" {
            currentProductVersion.lastError = endOfLifeError
        }
        return entities.EndOfLifeStatusPrimitives{}
    }
    for _, cycle := range s.endOfLifeResolver.GetCycles(currentProductVersion.version) {
        cycleKey := currentProductVersion.endOfLifeSlug + enums.CvesKeySeparatorEnum.END_OF_LIFE_CYCLE + cycle
        if cachedStatus, isCached := statusByCycle[cycleKey]; isCached {
            if cachedStatus.IsEol != nil || cachedStatus.LatestVersion != "" {
                return cachedStatus
            }
            continue
        }
        cycleInfo, isFound, err := s.cveSourcesReaderHttpRepository.GetEndOfLifeCycle(currentProductVersion.endOfLifeSlug, cycle)
        if err != nil {
            s.errors = append(s.errors, err.Error())
            s.endOfLifeErrorsBySlug[currentProductVersion.endOfLifeSlug] = err.Error()
            if currentProductVersion.lastError == "" {
                currentProductVersion.lastError = err.Error()
            }
            return entities.EndOfLifeStatusPrimitives{}
        }
        if !isFound {
            statusByCycle[cycleKey] = entities.EndOfLifeStatusPrimitives{}
            continue
        }
        endOfLifeStatus := s.endOfLifeResolver.GetStatus(cycleInfo, s.today)
        statusByCycle[cycleKey] = endOfLifeStatus
        return endOfLifeStatus
    }
    return entities.EndOfLifeStatusPrimitives{}
}

// updateEpss la probabilidad de explotacion de todos los CVE guardados, en lotes de EPSS_BATCH_SIZE.
func (s *CheckCvesService) updateEpss() error {
    cveIds, err := s.cvesReaderSqliteRepository.GetCveIds()
    if err != nil {
        return err
    }
    for start := 0; start < len(cveIds); start += enums.CvesLimitEnum.EPSS_BATCH_SIZE {
        chunk := cveIds[start:min(start+enums.CvesLimitEnum.EPSS_BATCH_SIZE, len(cveIds))]
        epssScores, err := s.cveSourcesReaderHttpRepository.GetEpssScores(chunk)
        if err != nil {
            s.errors = append(s.errors, err.Error())
            continue
        }
        for cveId, epssScore := range epssScores {
            if _, err := s.cvesWriterSqliteRepository.UpdateEpssByCveId(cveId, epssScore.Epss, epssScore.Percentile); err != nil {
                return err
            }
        }
    }
    return nil
}

// updateKev la lista de CISA una vez por pasada; si no se puede bajar, se apunta en errors y se queda lo que habia.
func (s *CheckCvesService) updateKev() error {
    kevDateAddedByCveId, err := s.cveSourcesReaderHttpRepository.GetKevDateAddedByCveId()
    if err != nil {
        s.errors = append(s.errors, err.Error())
        return nil
    }
    return s.cvesWriterSqliteRepository.UpdateKev(kevDateAddedByCveId)
}
