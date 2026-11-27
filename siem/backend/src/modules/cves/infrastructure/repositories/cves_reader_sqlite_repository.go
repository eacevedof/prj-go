package repositories

import (
    "encoding/json"
    "fmt"

    sharedservices "siem-backend/src/modules/shared/domain/services"
    sharedrepositories "siem-backend/src/modules/shared/infrastructure/repositories"

    "siem-backend/src/modules/cves/domain/enums"
    "siem-backend/src/modules/cves/domain/entities"
)

// CvesReaderSqliteRepository lecturas de lo que ha encontrado la pasada de CVE. Lo que es propio de SQLite se queda
// aqui: las columnas JSON salen decodificadas y los REAL que pueden ser NULL, como *float64 (nil = NULL). Una columna
// JSON que no se puede decodificar devuelve el error.
type CvesReaderSqliteRepository struct {
    sharedrepositories.AbstractSqliteRepository
}

func CvesReaderSqliteRepositoryGetInstance() *CvesReaderSqliteRepository {
    return &CvesReaderSqliteRepository{AbstractSqliteRepository: sharedrepositories.NewAbstractSqliteRepository()}
}

// GetCheckRows todas las comprobaciones (una por producto+version).
func (r *CvesReaderSqliteRepository) GetCheckRows() ([]map[string]any, error) {
    sql := `
        -- getCheckRows
        SELECT
            product, version, osv_package, is_supported, is_eol, eol_date, latest_version, checked_at, last_error
        FROM ` + "`app_cve_checks`" + `
        `
    return r.Query(sql)
}

// GetLastCheckedAt la ultima vez que se miro algo ("" si nunca).
func (r *CvesReaderSqliteRepository) GetLastCheckedAt() (string, error) {
    rows, err := r.Query("-- getLastCheckedAt\nSELECT COALESCE(MAX(checked_at), '') AS checked_at FROM `app_cve_checks`")
    if err != nil || len(rows) == 0 {
        return "", err
    }
    return sharedservices.ToString(rows[0][enums.CvesKeyEnum.CHECKED_AT]), nil
}

// GetModifiedAtByOsvId osv_id -> modified_at de lo que ya hay guardado (para no volver a pedir el detalle si no ha
// cambiado).
func (r *CvesReaderSqliteRepository) GetModifiedAtByOsvId() (map[string]string, error) {
    rows, err := r.Query("-- getModifiedAtByOsvId\nSELECT osv_id, COALESCE(modified_at, '') AS modified_at FROM `app_cve_vulnerabilities`")
    if err != nil {
        return nil, err
    }
    modifiedAtByOsvId := map[string]string{}
    for _, row := range rows {
        modifiedAtByOsvId[sharedservices.ToString(row[enums.CvesKeyEnum.OSV_ID])] = sharedservices.ToString(row[enums.CvesKeyEnum.MODIFIED_AT])
    }
    return modifiedAtByOsvId, nil
}

// GetVulnerabilityByOsvId la vulnerabilidad guardada (nil si no esta).
func (r *CvesReaderSqliteRepository) GetVulnerabilityByOsvId(osvId string) (*entities.CveStoredVulnerabilityPrimitives, error) {
    rows, err := r.Query(r.getVulnerabilitiesSelect()+`
        AND osv_id = ?
        `, osvId)
    if err != nil || len(rows) == 0 {
        return nil, err
    }
    return r.getStoredVulnerabilityOrFail(rows[0])
}

// GetVulnerabilityByCveIdOrOsvId para la ficha: acepta CVE-... o el id de OSV (nil si no esta). Si un CVE tiene varias
// entradas en OSV, la de mayor nota.
func (r *CvesReaderSqliteRepository) GetVulnerabilityByCveIdOrOsvId(cveIdOrOsvId string) (*entities.CveStoredVulnerabilityPrimitives, error) {
    rows, err := r.Query(r.getVulnerabilitiesSelect()+`
        AND (cve_id = ? OR osv_id = ?)
        ORDER BY osv_id = ? DESC, COALESCE(cvss_score, -1) DESC
        LIMIT 1
        `, cveIdOrOsvId, cveIdOrOsvId, cveIdOrOsvId)
    if err != nil || len(rows) == 0 {
        return nil, err
    }
    return r.getStoredVulnerabilityOrFail(rows[0])
}

// GetCveIds los CVE-... guardados (para EPSS).
func (r *CvesReaderSqliteRepository) GetCveIds() ([]string, error) {
    rows, err := r.Query("-- getCveIds\nSELECT DISTINCT cve_id FROM `app_cve_vulnerabilities` WHERE cve_id LIKE ? ORDER BY cve_id", enums.CveIdEnum.LIKE_PATTERN)
    if err != nil {
        return nil, err
    }
    cveIds := []string{}
    for _, row := range rows {
        cveIds = append(cveIds, sharedservices.ToString(row[enums.CvesKeyEnum.CVE_ID]))
    }
    return cveIds, nil
}

// GetKevCveIdsCount cuantos CVE distintos guardados estan marcados como KEV (lo que dice la BD, se haya podido bajar
// o no la lista en esta pasada).
func (r *CvesReaderSqliteRepository) GetKevCveIdsCount() (int, error) {
    sql := `
        -- getKevCveIdsCount
        SELECT
            COUNT(DISTINCT cve_id) AS n_rows
        FROM ` + "`app_cve_vulnerabilities`" + `
        WHERE 1=1
        AND is_kev = 1
        `
    rows, err := r.Query(sql)
    if err != nil || len(rows) == 0 {
        return 0, err
    }
    return sharedservices.ToInt(rows[0][enums.CvesKeyEnum.N_ROWS]), nil
}

// GetMatchRows cada producto+version con sus vulnerabilidades (lo que pinta la lista); cvss_score y epss como
// *float64.
func (r *CvesReaderSqliteRepository) GetMatchRows() ([]map[string]any, error) {
    sql := `
        -- getMatchRows
        SELECT
            m.product, m.version, m.fixed_version,
            v.cve_id, v.osv_id, v.summary, v.severity, v.cvss_score, v.epss, v.is_kev
        FROM ` + "`app_cve_component_matches`" + ` m
        INNER JOIN ` + "`app_cve_vulnerabilities`" + ` v ON v.id = m.vulnerability_id
        `
    rows, err := r.Query(sql)
    if err != nil {
        return nil, err
    }
    for _, row := range rows {
        row[enums.CvesKeyEnum.CVSS_SCORE] = r.getFloatOrNil(row[enums.CvesKeyEnum.CVSS_SCORE])
        row[enums.CvesKeyEnum.EPSS] = r.getFloatOrNil(row[enums.CvesKeyEnum.EPSS])
    }
    return rows, nil
}

// GetMatchRowsByVulnerabilityId a que producto+version afecta una vulnerabilidad (la ficha).
func (r *CvesReaderSqliteRepository) GetMatchRowsByVulnerabilityId(vulnerabilityId int) ([]map[string]any, error) {
    sql := fmt.Sprintf(`
        -- getMatchRowsByVulnerabilityId
        SELECT
            product, version, fixed_version
        FROM `+"`app_cve_component_matches`"+`
        WHERE 1=1
        AND vulnerability_id = %d
        ORDER BY product, version
        `, vulnerabilityId)
    return r.Query(sql)
}

func (r *CvesReaderSqliteRepository) getVulnerabilitiesSelect() string {
    return `
        -- getVulnerabilities
        SELECT
            id, osv_id, cve_id, aliases, summary, details, severity, cvss_score, cvss_vector, epss, epss_percentile,
            is_kev, COALESCE(kev_date_added, '') AS kev_date_added, COALESCE(published_at, '') AS published_at,
            COALESCE(modified_at, '') AS modified_at, "references", affected, checked_at
        FROM ` + "`app_cve_vulnerabilities`" + `
        WHERE 1=1
        `
}

// getStoredVulnerabilityOrFail una fila de getVulnerabilitiesSelect con sus columnas JSON decodificadas.
func (r *CvesReaderSqliteRepository) getStoredVulnerabilityOrFail(row map[string]any) (*entities.CveStoredVulnerabilityPrimitives, error) {
    aliases := []string{}
    if err := json.Unmarshal([]byte(sharedservices.ToString(row[enums.CvesKeyEnum.ALIASES])), &aliases); err != nil {
        return nil, err
    }
    references := []entities.CveReferencePrimitives{}
    if err := json.Unmarshal([]byte(sharedservices.ToString(row[enums.CvesKeyEnum.REFERENCES])), &references); err != nil {
        return nil, err
    }
    affected := []entities.CveAffectedRangePrimitives{}
    if err := json.Unmarshal([]byte(sharedservices.ToString(row[enums.CvesKeyEnum.AFFECTED])), &affected); err != nil {
        return nil, err
    }
    return &entities.CveStoredVulnerabilityPrimitives{
        CveVulnerabilityPrimitives: entities.CveVulnerabilityPrimitives{
            OsvId:       sharedservices.GetTrimmedString(row, enums.CvesKeyEnum.OSV_ID),
            CveId:       sharedservices.GetTrimmedString(row, enums.CvesKeyEnum.CVE_ID),
            Aliases:     aliases,
            Summary:     sharedservices.GetTrimmedString(row, enums.CvesKeyEnum.SUMMARY),
            Details:     sharedservices.GetTrimmedString(row, enums.CvesKeyEnum.DETAILS),
            Severity:    sharedservices.GetTrimmedString(row, enums.CvesKeyEnum.SEVERITY),
            CvssScore:   r.getFloatOrNil(row[enums.CvesKeyEnum.CVSS_SCORE]),
            CvssVector:  sharedservices.GetTrimmedString(row, enums.CvesKeyEnum.CVSS_VECTOR),
            PublishedAt: sharedservices.GetTrimmedString(row, enums.CvesKeyEnum.PUBLISHED_AT),
            ModifiedAt:  sharedservices.GetTrimmedString(row, enums.CvesKeyEnum.MODIFIED_AT),
            References:  references,
            Affected:    affected,
        },
        Id:             sharedservices.ToInt(row[enums.CvesKeyEnum.ID]),
        Epss:           r.getFloatOrNil(row[enums.CvesKeyEnum.EPSS]),
        EpssPercentile: r.getFloatOrNil(row[enums.CvesKeyEnum.EPSS_PERCENTILE]),
        IsKev:          sharedservices.ToInt(row[enums.CvesKeyEnum.IS_KEV]) == 1,
        KevDateAdded:   sharedservices.GetTrimmedString(row, enums.CvesKeyEnum.KEV_DATE_ADDED),
    }, nil
}

// getFloatOrNil un REAL de SQLite (float64, o int64 si es entero) o NULL.
func (r *CvesReaderSqliteRepository) getFloatOrNil(rawValue any) *float64 {
    switch typedValue := rawValue.(type) {
    case float64:
        return &typedValue
    case int64:
        value := float64(typedValue)
        return &value
    case int:
        value := float64(typedValue)
        return &value
    }
    return nil
}
