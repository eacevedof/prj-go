package checkcves

import sharedservices "siem-backend/src/modules/shared/domain/services"

// CheckCvesPrimitives lo que imprime ./console cve-check (y lo que loguea el worker si hay errores).
type CheckCvesPrimitives struct {
    ProductVersions          int      `json:"product_versions"`
    SupportedProductVersions int      `json:"supported_product_versions"`
    AffectedProductVersions  int      `json:"affected_product_versions"`
    Vulnerabilities          int      `json:"vulnerabilities"`
    FetchedDetails           int      `json:"fetched_details"`
    KevVulnerabilities       int      `json:"kev_vulnerabilities"`
    EolProductVersions       int      `json:"eol_product_versions"`
    DeletedStaleComponents   int      `json:"deleted_stale_components"`
    Errors                   []string `json:"errors"`
}

type CheckCvesResultDto struct {
    // pares producto+version del inventario, los que se pueden consultar y los que tienen alguna vulnerabilidad
    productVersions          int
    supportedProductVersions int
    affectedProductVersions  int
    // vulnerabilidades distintas encontradas y cuantas se han pedido a OSV (el resto no habia cambiado)
    vulnerabilities    int
    fetchedDetails     int
    kevVulnerabilities int
    eolProductVersions int
    // piezas del inventario que el agente ya no confirma (se borran)
    deletedStaleComponents int
    // fallos de red de esta pasada (no la paran)
    errors []string
}

func CheckCvesResultDtoFromPrimitives(primitives map[string]any) *CheckCvesResultDto {
    errors, _ := primitives["errors"].([]string)
    if errors == nil {
        errors = []string{}
    }
    return &CheckCvesResultDto{
        productVersions:          sharedservices.GetInt(primitives, "productVersions"),
        supportedProductVersions: sharedservices.GetInt(primitives, "supportedProductVersions"),
        affectedProductVersions:  sharedservices.GetInt(primitives, "affectedProductVersions"),
        vulnerabilities:          sharedservices.GetInt(primitives, "vulnerabilities"),
        fetchedDetails:           sharedservices.GetInt(primitives, "fetchedDetails"),
        kevVulnerabilities:       sharedservices.GetInt(primitives, "kevVulnerabilities"),
        eolProductVersions:       sharedservices.GetInt(primitives, "eolProductVersions"),
        deletedStaleComponents:   sharedservices.GetInt(primitives, "deletedStaleComponents"),
        errors:                   errors,
    }
}

func (d *CheckCvesResultDto) GetErrors() []string {
    return d.errors
}

func (d *CheckCvesResultDto) ToArray() CheckCvesPrimitives {
    return CheckCvesPrimitives{
        ProductVersions:          d.productVersions,
        SupportedProductVersions: d.supportedProductVersions,
        AffectedProductVersions:  d.affectedProductVersions,
        Vulnerabilities:          d.vulnerabilities,
        FetchedDetails:           d.fetchedDetails,
        KevVulnerabilities:       d.kevVulnerabilities,
        EolProductVersions:       d.eolProductVersions,
        DeletedStaleComponents:   d.deletedStaleComponents,
        Errors:                   d.errors,
    }
}
