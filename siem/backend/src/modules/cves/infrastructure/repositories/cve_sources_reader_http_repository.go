package repositories

import (
    "bytes"
    "encoding/json"
    "errors"
    "io"
    "net/http"
    "net/url"
    "strconv"
    "strings"
    "time"

    "siem-backend/src/core/config"

    sharedenums "siem-backend/src/modules/shared/domain/enums"
    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/infrastructure/repositories/configuration"

    "siem-backend/src/modules/cves/domain/enums"
    "siem-backend/src/modules/cves/domain/entities"
)

// CveSourcesReaderHttpRepository las fuentes publicas de CVE (sin clave): OSV, EPSS de FIRST, la lista KEV de CISA y
// endoflife.date. Solo se envia nombre de paquete y version, con un User-Agent generico (gosiem/<version>). Cada
// llamada tiene su tiempo maximo; un error vuelve tal cual (quien llama decide si sigue).
type CveSourcesReaderHttpRepository struct {
    httpClient *http.Client
    userAgent  string
}

func CveSourcesReaderHttpRepositoryGetInstance() *CveSourcesReaderHttpRepository {
    return &CveSourcesReaderHttpRepository{
        httpClient: &http.Client{Timeout: time.Duration(enums.CvesLimitEnum.HTTP_TIMEOUT_SECONDS) * time.Second},
        userAgent:  config.Tr(enums.CveSourceEnum.USER_AGENT, configuration.GetInstance().GetAppVersion()),
    }
}

// GetOsvVulnRefs POST /v1/querybatch: para cada consulta (mismo orden), sus vulnerabilidades.
func (r *CveSourcesReaderHttpRepository) GetOsvVulnRefs(osvQueries []entities.OsvQueryPrimitives) ([][]entities.OsvVulnRefPrimitives, error) {
    queries := make([]map[string]any, 0, len(osvQueries))
    for _, osvQuery := range osvQueries {
        queries = append(queries, map[string]any{
            enums.CveSourceKeyEnum.PACKAGE: map[string]any{
                enums.CveSourceKeyEnum.NAME:      osvQuery.OsvPackage,
                enums.CveSourceKeyEnum.ECOSYSTEM: enums.CveSourceEnum.OSV_ECOSYSTEM,
            },
            enums.CveSourceKeyEnum.VERSION: osvQuery.Version,
        })
    }
    response := map[string]any{}
    requestBody := map[string]any{enums.CveSourceKeyEnum.QUERIES: queries}
    if _, err := r.doJson(http.MethodPost, enums.CveSourceEnum.OSV_QUERY_BATCH_URL, requestBody, &response, r.httpClient); err != nil {
        return nil, err
    }

    vulnRefsByQuery := make([][]entities.OsvVulnRefPrimitives, len(osvQueries))
    rawResults, _ := response[enums.CveSourceKeyEnum.RESULTS].([]any)
    for index := range osvQueries {
        vulnRefsByQuery[index] = []entities.OsvVulnRefPrimitives{}
        if index >= len(rawResults) {
            continue
        }
        result, _ := rawResults[index].(map[string]any)
        rawVulns, _ := result[enums.CveSourceKeyEnum.VULNS].([]any)
        for _, rawVuln := range rawVulns {
            vuln, _ := rawVuln.(map[string]any)
            if id := sharedservices.GetTrimmedString(vuln, enums.CveSourceKeyEnum.ID); id != "" {
                vulnRefsByQuery[index] = append(vulnRefsByQuery[index], entities.OsvVulnRefPrimitives{
                    Id: id, Modified: sharedservices.GetTrimmedString(vuln, enums.CveSourceKeyEnum.MODIFIED),
                })
            }
        }
    }
    return vulnRefsByQuery, nil
}

// GetOsvVulnerability GET /v1/vulns/{id}: el detalle completo (ya decodificado).
func (r *CveSourcesReaderHttpRepository) GetOsvVulnerability(osvId string) (map[string]any, error) {
    detail := map[string]any{}
    _, err := r.doJson(http.MethodGet, enums.CveSourceEnum.OSV_VULN_URL+url.PathEscape(osvId), nil, &detail, r.httpClient)
    return detail, err
}

// GetEpssScores api.first.org para unos CVE (como mucho EPSS_BATCH_SIZE por llamada: lo trocea quien llama).
func (r *CveSourcesReaderHttpRepository) GetEpssScores(cveIds []string) (map[string]entities.EpssScorePrimitives, error) {
    response := map[string]any{}
    if _, err := r.doJson(http.MethodGet, enums.CveSourceEnum.EPSS_URL+strings.Join(cveIds, enums.CveSourceEnum.EPSS_CVE_SEPARATOR), nil, &response, r.httpClient); err != nil {
        return nil, err
    }
    scores := map[string]entities.EpssScorePrimitives{}
    rawRows, _ := response[enums.CveSourceKeyEnum.DATA].([]any)
    for _, rawRow := range rawRows {
        row, _ := rawRow.(map[string]any)
        cveId := sharedservices.GetTrimmedString(row, enums.CveSourceKeyEnum.CVE)
        epss, errEpss := strconv.ParseFloat(sharedservices.GetTrimmedString(row, enums.CveSourceKeyEnum.EPSS), 64)
        percentile, errPercentile := strconv.ParseFloat(sharedservices.GetTrimmedString(row, enums.CveSourceKeyEnum.PERCENTILE), 64)
        if cveId == "" || errEpss != nil || errPercentile != nil {
            continue
        }
        scores[cveId] = entities.EpssScorePrimitives{Epss: epss, Percentile: percentile}
    }
    return scores, nil
}

// GetKevDateAddedByCveId la lista de CISA de vulnerabilidades que ya se explotan: cve -> fecha de alta.
func (r *CveSourcesReaderHttpRepository) GetKevDateAddedByCveId() (map[string]string, error) {
    response := map[string]any{}
    kevClient := &http.Client{Timeout: time.Duration(enums.CvesLimitEnum.KEV_TIMEOUT_SECONDS) * time.Second}
    if _, err := r.doJson(http.MethodGet, enums.CveSourceEnum.KEV_URL, nil, &response, kevClient); err != nil {
        return nil, err
    }
    kevDateAddedByCveId := map[string]string{}
    rawVulnerabilities, _ := response[enums.CveSourceKeyEnum.VULNERABILITIES].([]any)
    for _, rawVulnerability := range rawVulnerabilities {
        vulnerability, _ := rawVulnerability.(map[string]any)
        if cveId := sharedservices.GetTrimmedString(vulnerability, enums.CveSourceKeyEnum.KEV_CVE_ID); cveId != "" {
            kevDateAddedByCveId[cveId] = sharedservices.GetTrimmedString(vulnerability, enums.CveSourceKeyEnum.DATE_ADDED)
        }
    }
    if len(kevDateAddedByCveId) == 0 {
        return nil, errors.New(enums.CvesMessageEnum.KEV_LIST_IS_EMPTY)
    }
    return kevDateAddedByCveId, nil
}

// GetEndOfLifeCycle endoflife.date de un ciclo (8.2); found false si el ciclo no existe (404: es un dato, no un fallo).
func (r *CveSourcesReaderHttpRepository) GetEndOfLifeCycle(endOfLifeSlug string, cycle string) (map[string]any, bool, error) {
    cycleInfo := map[string]any{}
    requestUrl := config.Tr(enums.CveSourceEnum.END_OF_LIFE_URL, url.PathEscape(endOfLifeSlug), url.PathEscape(cycle))
    statusCode, err := r.doJson(http.MethodGet, requestUrl, nil, &cycleInfo, r.httpClient)
    if statusCode == http.StatusNotFound {
        return nil, false, nil
    }
    if err != nil {
        return nil, false, err
    }
    return cycleInfo, true, nil
}

// doJson la peticion y su respuesta JSON en target. Devuelve el status (0 si no hubo respuesta); todo lo que no sea
// 200 vuelve tambien como error (quien trate un status como dato, p. ej. el 404 de endoflife.date, lo mira antes).
func (r *CveSourcesReaderHttpRepository) doJson(method string, requestUrl string, body any, target any, httpClient *http.Client) (int, error) {
    var bodyReader io.Reader
    if body != nil {
        rawBody, err := json.Marshal(body)
        if err != nil {
            return 0, err
        }
        bodyReader = bytes.NewReader(rawBody)
    }
    request, err := http.NewRequest(method, requestUrl, bodyReader)
    if err != nil {
        return 0, err
    }
    request.Header.Set(sharedenums.HttpEnum.HEADER_USER_AGENT, r.userAgent)
    request.Header.Set(sharedenums.HttpEnum.HEADER_ACCEPT, sharedenums.HttpEnum.CONTENT_TYPE_JSON)
    if body != nil {
        request.Header.Set(sharedenums.HttpEnum.HEADER_CONTENT_TYPE, sharedenums.HttpEnum.CONTENT_TYPE_JSON)
    }
    response, err := httpClient.Do(request)
    if err != nil {
        return 0, err
    }
    defer response.Body.Close()

    rawResponse, err := io.ReadAll(io.LimitReader(response.Body, enums.CvesLimitEnum.MAX_RESPONSE_BYTES))
    if err != nil {
        return response.StatusCode, err
    }
    if response.StatusCode != http.StatusOK {
        return response.StatusCode, errors.New(config.Tr(enums.CvesMessageEnum.HTTP_X_ANSWERED_X, requestUrl, response.StatusCode))
    }
    return response.StatusCode, json.Unmarshal(rawResponse, target)
}
