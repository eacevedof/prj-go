package repositories

import (
    "errors"
    "fmt"

    "siem-backend/src/core/config"

    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/infrastructure/components/jsonencoder"
    sharedrepositories "siem-backend/src/modules/shared/infrastructure/repositories"

    "siem-backend/src/modules/cves/domain/enums"
    "siem-backend/src/modules/cves/domain/entities"
)

// CvesWriterSqliteRepository escribe lo que encuentra la pasada de CVE: comprobaciones, vulnerabilidades y que
// vulnerabilidades afectan a cada producto+version.
type CvesWriterSqliteRepository struct {
    sharedrepositories.AbstractSqliteRepository
    jsonEncoder *jsonencoder.JsonEncoder
}

func CvesWriterSqliteRepositoryGetInstance() *CvesWriterSqliteRepository {
    return &CvesWriterSqliteRepository{
        AbstractSqliteRepository: sharedrepositories.NewAbstractSqliteRepository(),
        jsonEncoder:              jsonencoder.GetInstance(),
    }
}

// UpsertCheck una fila por producto+version. Con last_error (OSV o endoflife.date han fallado) checked_at no avanza si
// la fila ya estaba: se queda la fecha de la ultima comprobacion buena (una fila nueva lleva la de ahora).
func (r *CvesWriterSqliteRepository) UpsertCheck(cveCheckPrimitives entities.CveCheckPrimitives) (int, error) {
    sql := `
        -- upsertCheck
        INSERT INTO ` + "`app_cve_checks`" + `
            (product, version, osv_package, is_supported, is_eol, eol_date, latest_version, checked_at, last_error)
        VALUES
            (?, ?, ?, ?, ?, ?, ?, ?, ?)
        ON CONFLICT (product, version) DO UPDATE SET
            osv_package = excluded.osv_package, is_supported = excluded.is_supported, is_eol = excluded.is_eol,
            eol_date = excluded.eol_date, latest_version = excluded.latest_version,
            checked_at = CASE WHEN excluded.last_error = '' THEN excluded.checked_at ELSE app_cve_checks.checked_at END,
            last_error = excluded.last_error
        `
    return r.Execute(sql,
        cveCheckPrimitives.Product,
        cveCheckPrimitives.Version,
        cveCheckPrimitives.OsvPackage,
        r.getBoolInt(cveCheckPrimitives.IsSupported),
        r.getNullableBoolInt(cveCheckPrimitives.IsEol),
        r.getNullableString(cveCheckPrimitives.EolDate),
        cveCheckPrimitives.LatestVersion,
        cveCheckPrimitives.CheckedAt,
        cveCheckPrimitives.LastError,
    )
}

// UpsertVulnerability por osv_id; devuelve su id (RETURNING: el mismo con alta o con cambio). EPSS y KEV no se tocan
// aqui (UpdateEpssByCveId, UpdateKev). Un fallo al codificar las columnas JSON vuelve sin escribir nada. Sin
// fila en el RETURNING (id 0) devuelve error: un id 0 enlazaria matches a nada.
func (r *CvesWriterSqliteRepository) UpsertVulnerability(cveVulnerabilityPrimitives *entities.CveVulnerabilityPrimitives, checkedAt string) (int, error) {
    aliasesJson, err := r.jsonEncoder.GetJsonOrFail(cveVulnerabilityPrimitives.Aliases)
    if err != nil {
        return 0, err
    }
    referencesJson, err := r.jsonEncoder.GetJsonOrFail(cveVulnerabilityPrimitives.References)
    if err != nil {
        return 0, err
    }
    affectedJson, err := r.jsonEncoder.GetJsonOrFail(cveVulnerabilityPrimitives.Affected)
    if err != nil {
        return 0, err
    }
    var cvssScore any
    if cveVulnerabilityPrimitives.CvssScore != nil {
        cvssScore = *cveVulnerabilityPrimitives.CvssScore
    }
    sql := `
        -- upsertVulnerability
        INSERT INTO ` + "`app_cve_vulnerabilities`" + `
            (osv_id, cve_id, aliases, summary, details, severity, cvss_score, cvss_vector, published_at, modified_at,
            "references", affected, checked_at)
        VALUES
            (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
        ON CONFLICT (osv_id) DO UPDATE SET
            cve_id = excluded.cve_id, aliases = excluded.aliases, summary = excluded.summary, details = excluded.details,
            severity = excluded.severity, cvss_score = excluded.cvss_score, cvss_vector = excluded.cvss_vector,
            published_at = excluded.published_at, modified_at = excluded.modified_at, "references" = excluded."references",
            affected = excluded.affected, checked_at = excluded.checked_at
        RETURNING id
        `
    rows, err := r.Query(sql,
        cveVulnerabilityPrimitives.OsvId,
        cveVulnerabilityPrimitives.CveId,
        aliasesJson,
        cveVulnerabilityPrimitives.Summary,
        cveVulnerabilityPrimitives.Details,
        cveVulnerabilityPrimitives.Severity,
        cvssScore,
        cveVulnerabilityPrimitives.CvssVector,
        r.getNullableString(cveVulnerabilityPrimitives.PublishedAt),
        r.getNullableString(cveVulnerabilityPrimitives.ModifiedAt),
        referencesJson,
        affectedJson,
        checkedAt,
    )
    if err != nil {
        return 0, err
    }
    vulnerabilityId := 0
    if len(rows) > 0 {
        vulnerabilityId = sharedservices.ToInt(rows[0][enums.CvesKeyEnum.ID])
    }
    if vulnerabilityId == 0 {
        return 0, errors.New(config.Tr(enums.CvesMessageEnum.VULNERABILITY_X_NOT_SAVED, cveVulnerabilityPrimitives.OsvId))
    }
    return vulnerabilityId, nil
}

// ReplaceMatches las vulnerabilidades de un producto+version pasan a ser exactamente estas (las que ya no salen se
// borran: se ha publicado que no le afectan o se ha corregido el rango).
func (r *CvesWriterSqliteRepository) ReplaceMatches(product string, version string, cveMatchesPrimitives []entities.CveMatchPrimitives, checkedAt string) error {
    return r.RunInTransaction(func() error {
        deleteSql := `
            -- deleteMatches
            DELETE FROM ` + "`app_cve_component_matches`" + `
            WHERE 1=1
            AND product = ?
            AND version = ?
            `
        if _, err := r.Execute(deleteSql, product, version); err != nil {
            return err
        }
        for _, cveMatchPrimitives := range cveMatchesPrimitives {
            insertSql := fmt.Sprintf(`
                -- insertMatch
                INSERT OR IGNORE INTO `+"`app_cve_component_matches`"+`
                    (product, version, vulnerability_id, fixed_version, checked_at)
                VALUES
                    (?, ?, %d, ?, ?)
                `, cveMatchPrimitives.VulnerabilityId)
            if _, err := r.Execute(insertSql, product, version, cveMatchPrimitives.FixedVersion, checkedAt); err != nil {
                return err
            }
        }
        return nil
    })
}

// UpdateEpssByCveId la probabilidad de explotacion a 30 dias de api.first.org (0-1) y su percentil.
func (r *CvesWriterSqliteRepository) UpdateEpssByCveId(cveId string, epss float64, epssPercentile float64) (int, error) {
    sql := `
        -- updateEpssByCveId
        UPDATE ` + "`app_cve_vulnerabilities`" + `
        SET epss = ?, epss_percentile = ?
        WHERE 1=1
        AND cve_id = ?
        `
    return r.Execute(sql, epss, epssPercentile, cveId)
}

// UpdateKev marca como explotadas las que estan en la lista KEV de CISA (cve -> fecha de alta) y desmarca el resto:
// un UPDATE por cada CVE de la lista (los que no estan guardados no tocan ninguna fila).
func (r *CvesWriterSqliteRepository) UpdateKev(kevDateAddedByCveId map[string]string) error {
    return r.RunInTransaction(func() error {
        resetSql := "-- resetKev\nUPDATE `app_cve_vulnerabilities` SET is_kev = 0, kev_date_added = NULL"
        if _, err := r.Execute(resetSql); err != nil {
            return err
        }
        updateSql := `
            -- updateKev
            UPDATE ` + "`app_cve_vulnerabilities`" + `
            SET is_kev = 1, kev_date_added = ?
            WHERE 1=1
            AND cve_id = ?
            `
        for cveId, dateAdded := range kevDateAddedByCveId {
            if _, err := r.Execute(updateSql, r.getNullableString(dateAdded), cveId); err != nil {
                return err
            }
        }
        return nil
    })
}

// DeleteUnusedChecksAndVulnerabilities lo que ya no corresponde a nada del inventario: comprobaciones de
// producto+version que ya no hay y vulnerabilidades que no afectan a ninguno.
func (r *CvesWriterSqliteRepository) DeleteUnusedChecksAndVulnerabilities() error {
    statements := []string{
        "-- deleteUnusedMatches\nDELETE FROM `app_cve_component_matches` WHERE NOT EXISTS (SELECT 1 FROM `app_infra_components` c WHERE c.product = app_cve_component_matches.product AND c.version = app_cve_component_matches.version)",
        "-- deleteUnusedChecks\nDELETE FROM `app_cve_checks` WHERE NOT EXISTS (SELECT 1 FROM `app_infra_components` c WHERE c.product = app_cve_checks.product AND c.version = app_cve_checks.version)",
        "-- deleteUnusedVulnerabilities\nDELETE FROM `app_cve_vulnerabilities` WHERE NOT EXISTS (SELECT 1 FROM `app_cve_component_matches` m WHERE m.vulnerability_id = app_cve_vulnerabilities.id)",
    }
    for _, statement := range statements {
        if _, err := r.Execute(statement); err != nil {
            return err
        }
    }
    return nil
}

func (r *CvesWriterSqliteRepository) getBoolInt(isTrue bool) int {
    if isTrue {
        return 1
    }
    return 0
}

func (r *CvesWriterSqliteRepository) getNullableBoolInt(isTrue *bool) any {
    if isTrue == nil {
        return nil
    }
    return r.getBoolInt(*isTrue)
}

func (r *CvesWriterSqliteRepository) getNullableString(text string) any {
    if text == "" {
        return nil
    }
    return text
}
