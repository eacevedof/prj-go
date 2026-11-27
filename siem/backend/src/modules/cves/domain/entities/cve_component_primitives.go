package entities

// CveSummaryPrimitives una vulnerabilidad en la lista de un componente (GET /api/v1/cves).
type CveSummaryPrimitives struct {
    CveId        string   `json:"cve_id"`
    OsvId        string   `json:"osv_id"`
    Summary      string   `json:"summary"`
    Severity     string   `json:"severity"`
    CvssScore    *float64 `json:"cvss_score"`
    Epss         *float64 `json:"epss"`
    IsKev        bool     `json:"is_kev"`
    FixedVersion string   `json:"fixed_version"`
    SourceUrl    string   `json:"source_url"`
}

// CveComponentBasePrimitives una pieza del inventario (agente x componente) y lo que se sabe de su producto+version.
type CveComponentBasePrimitives struct {
    ProjectUuid string `json:"project_uuid"`
    ProjectName string `json:"project_name"`
    AgentUuid   string `json:"agent_uuid"`
    AgentName   string `json:"agent_name"`
    HostName    string `json:"host_name"`
    Origin      string `json:"origin"`
    Product     string `json:"product"`
    Version     string `json:"version"`
    Name        string `json:"name"`
    Image       string `json:"image"`
    IsExposed   bool   `json:"is_exposed"`
    IsSupported bool   `json:"is_supported"`
    IsEol       *bool  `json:"is_eol"`
    EolDate     string `json:"eol_date"`
    CheckedAt   string `json:"checked_at"`
}

// CveComponentPrimitives una pieza en la lista (GET /api/v1/cves) con sus vulnerabilidades ([] si no tiene).
type CveComponentPrimitives struct {
    CveComponentBasePrimitives
    Cves []CveSummaryPrimitives `json:"cves"`
}

// CveAffectedComponentPrimitives una pieza afectada en la ficha de una vulnerabilidad, con la version que la arregla.
type CveAffectedComponentPrimitives struct {
    CveComponentBasePrimitives
    FixedVersion string `json:"fixed_version"`
}

// CveDetailPrimitives la ficha de una vulnerabilidad y los componentes del inventario a los que afecta.
type CveDetailPrimitives struct {
    CveId          string                           `json:"cve_id"`
    OsvId          string                           `json:"osv_id"`
    Aliases        []string                         `json:"aliases"`
    Summary        string                           `json:"summary"`
    Details        string                           `json:"details"`
    Severity       string                           `json:"severity"`
    CvssScore      *float64                         `json:"cvss_score"`
    CvssVector     string                           `json:"cvss_vector"`
    Epss           *float64                         `json:"epss"`
    EpssPercentile *float64                         `json:"epss_percentile"`
    IsKev          bool                             `json:"is_kev"`
    KevDateAdded   string                           `json:"kev_date_added"`
    PublishedAt    string                           `json:"published_at"`
    ModifiedAt     string                           `json:"modified_at"`
    Affected       []CveAffectedRangePrimitives     `json:"affected"`
    References     []CveReferencePrimitives         `json:"references"`
    SourceUrl      string                           `json:"source_url"`
    OsvUrl         string                           `json:"osv_url"`
    Components     []CveAffectedComponentPrimitives `json:"components"`
}
