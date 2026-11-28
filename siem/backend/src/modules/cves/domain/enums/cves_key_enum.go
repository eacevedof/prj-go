package enums

// CvesKeyEnum claves de la API de cves (GET /api/v1/cves y /api/v1/cves/:cve_id) y columnas de sus tablas.
var CvesKeyEnum = struct {
    ID              string
    CVE_ID          string
    OSV_ID          string
    ALIASES         string
    SUMMARY         string
    DETAILS         string
    SEVERITY        string
    CVSS_SCORE      string
    CVSS_VECTOR     string
    EPSS            string
    EPSS_PERCENTILE string
    IS_KEV          string
    KEV_DATE_ADDED  string
    PUBLISHED_AT    string
    MODIFIED_AT     string
    REFERENCES      string
    AFFECTED        string
    FIXED_VERSION   string
    SOURCE_URL      string
    OSV_URL         string

    PROJECT_UUID   string
    PROJECT_NAME   string
    AGENT_UUID     string
    AGENT_NAME     string
    HOST_NAME      string
    ORIGIN         string
    PRODUCT        string
    VERSION        string
    VERSION_SOURCE string
    NAME           string
    IMAGE          string
    EXE            string
    IS_EXPOSED     string
    PORTS          string
    IS_SUPPORTED   string
    IS_EOL         string
    EOL_DATE       string
    LATEST_VERSION string
    LAST_ERROR     string
    CHECKED_AT     string
    CVES           string

    NEXT_CHECK_AT          string
    CHECK_INTERVAL_SECONDS string
    COMPONENTS             string
    N_ROWS                 string
}{
    ID:              "id",
    CVE_ID:          "cve_id",
    OSV_ID:          "osv_id",
    ALIASES:         "aliases",
    SUMMARY:         "summary",
    DETAILS:         "details",
    SEVERITY:        "severity",
    CVSS_SCORE:      "cvss_score",
    CVSS_VECTOR:     "cvss_vector",
    EPSS:            "epss",
    EPSS_PERCENTILE: "epss_percentile",
    IS_KEV:          "is_kev",
    KEV_DATE_ADDED:  "kev_date_added",
    PUBLISHED_AT:    "published_at",
    MODIFIED_AT:     "modified_at",
    REFERENCES:      "references",
    AFFECTED:        "affected",
    FIXED_VERSION:   "fixed_version",
    SOURCE_URL:      "source_url",
    OSV_URL:         "osv_url",

    PROJECT_UUID:   "project_uuid",
    PROJECT_NAME:   "project_name",
    AGENT_UUID:     "agent_uuid",
    AGENT_NAME:     "agent_name",
    HOST_NAME:      "host_name",
    ORIGIN:         "origin",
    PRODUCT:        "product",
    VERSION:        "version",
    VERSION_SOURCE: "version_source",
    NAME:           "name",
    IMAGE:          "image",
    EXE:            "exe",
    IS_EXPOSED:     "is_exposed",
    PORTS:          "ports",
    IS_SUPPORTED:   "is_supported",
    IS_EOL:         "is_eol",
    EOL_DATE:       "eol_date",
    LATEST_VERSION: "latest_version",
    LAST_ERROR:     "last_error",
    CHECKED_AT:     "checked_at",
    CVES:           "cves",

    NEXT_CHECK_AT:          "next_check_at",
    CHECK_INTERVAL_SECONDS: "check_interval_seconds",
    COMPONENTS:             "components",
    N_ROWS:                 "n_rows",
}

const (
    cveSeverityCritical = "critical"
    cveSeverityHigh     = "high"
    cveSeverityMedium   = "medium"
    cveSeverityLow      = "low"
    cveSeverityUnknown  = "unknown"
)

// CveSeverityEnum gravedad normalizada de una vulnerabilidad (de su CVSS o de lo que diga OSV). RANKS: para ordenar
// (mas alto = peor). ..._MIN_SCORE: las bandas de la especificacion CVSS v3.x (9+ critical, 7+ high, 4+ medium, >0
// low). NO_RANK / NO_SCORE: el centinela al ordenar de lo que no tiene gravedad o nota (va detras de todo).
var CveSeverityEnum = struct {
    CRITICAL string
    HIGH     string
    MEDIUM   string
    LOW      string
    UNKNOWN  string
    RANKS    map[string]int

    CRITICAL_MIN_SCORE float64
    HIGH_MIN_SCORE     float64
    MEDIUM_MIN_SCORE   float64

    NO_RANK  int
    NO_SCORE float64
}{
    CRITICAL: cveSeverityCritical,
    HIGH:     cveSeverityHigh,
    MEDIUM:   cveSeverityMedium,
    LOW:      cveSeverityLow,
    UNKNOWN:  cveSeverityUnknown,
    RANKS: map[string]int{
        cveSeverityCritical: 4, cveSeverityHigh: 3, cveSeverityMedium: 2, cveSeverityLow: 1, cveSeverityUnknown: 0,
    },

    CRITICAL_MIN_SCORE: 9,
    HIGH_MIN_SCORE:     7,
    MEDIUM_MIN_SCORE:   4,

    NO_RANK:  -1,
    NO_SCORE: -1,
}

// CveIdEnum la forma de un id CVE (CVE-2024-31449): lo que buscan EPSS, KEV y NVD. LIKE_PATTERN: el filtro SQL de los
// CVE guardados (se enlaza como parametro).
var CveIdEnum = struct {
    PREFIX       string
    LIKE_PATTERN string
}{
    PREFIX:       "CVE-",
    LIKE_PATTERN: "CVE-%",
}

// CvesKeySeparatorEnum separadores de las claves que se montan en memoria: producto|version (cruce de inventario,
// comprobaciones y vulnerabilidades), origen|donde|producto (clave de una pieza del inventario: la misma que usa el
// agente entre dos pasadas) y slug/ciclo (cache de endoflife.date en la pasada).
var CvesKeySeparatorEnum = struct {
    PRODUCT_VERSION   string
    COMPONENT_KEY     string
    END_OF_LIFE_CYCLE string
}{
    PRODUCT_VERSION:   "|",
    COMPONENT_KEY:     "|",
    END_OF_LIFE_CYCLE: "/",
}

// CveSourceEnum servicios publicos (sin clave) a los que se pregunta. Solo viajan nombre de producto y version.
var CveSourceEnum = struct {
    OSV_QUERY_BATCH_URL string
    OSV_VULN_URL        string
    OSV_ECOSYSTEM       string
    EPSS_URL            string
    KEV_URL             string
    END_OF_LIFE_URL     string
    NVD_DETAIL_URL      string
    OSV_DETAIL_URL      string
    USER_AGENT          string
    // separador de los CVE de una consulta EPSS (?cve=CVE-1,CVE-2)
    EPSS_CVE_SEPARATOR  string
    // esquemas de enlace que se aceptan en las referencias de una vulnerabilidad
    HTTP_SCHEME         string
    HTTPS_SCHEME        string
}{
    OSV_QUERY_BATCH_URL: "https://api.osv.dev/v1/querybatch",
    OSV_VULN_URL:        "https://api.osv.dev/v1/vulns/",
    OSV_ECOSYSTEM:       "Bitnami",
    EPSS_URL:            "https://api.first.org/data/v1/epss?cve=",
    KEV_URL:             "https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json",
    END_OF_LIFE_URL:     "https://endoflife.date/api/{0}/{1}.json",
    NVD_DETAIL_URL:      "https://nvd.nist.gov/vuln/detail/",
    OSV_DETAIL_URL:      "https://osv.dev/vulnerability/",
    USER_AGENT:          "gosiem/{0}",
    EPSS_CVE_SEPARATOR:  ",",
    HTTP_SCHEME:         "http",
    HTTPS_SCHEME:        "https",
}

// CvesLimitEnum tamaños de lote, tiempos y recortes.
//   - OSV_BATCH_SIZE / EPSS_BATCH_SIZE: consultas por peticion (como cve_check.py).
//   - HTTP_TIMEOUT_SECONDS / KEV_TIMEOUT_SECONDS: lo que se espera a cada servicio (la lista KEV pesa ~1,5 MB).
//   - OSV_DETAIL_WORKERS: detalles de OSV que se piden a la vez (el resto de llamadas van de una en una).
//   - FIRST_CHECK_DELAY_SECONDS: la primera pasada del worker, al poco de arrancar (no en el mismo arranque).
//   - STALE_COMPONENT_SECONDS: una pieza que el agente no confirma (present cada 24 h) en este tiempo (72 h) se da por
//     ida (agente apagado, monitor borrado).
//   - MAX_REFERENCES / MAX_AFFECTED / MAX_DETAILS_LENGTH: recortes de lo que se guarda de cada vulnerabilidad.
var CvesLimitEnum = struct {
    OSV_BATCH_SIZE            int
    EPSS_BATCH_SIZE           int
    HTTP_TIMEOUT_SECONDS      int
    KEV_TIMEOUT_SECONDS       int
    MAX_RESPONSE_BYTES        int64
    OSV_DETAIL_WORKERS        int
    FIRST_CHECK_DELAY_SECONDS int
    STALE_COMPONENT_SECONDS   int
    MAX_REFERENCES            int
    MAX_AFFECTED              int
    MAX_DETAILS_LENGTH        int
}{
    OSV_BATCH_SIZE:            400,
    EPSS_BATCH_SIZE:           80,
    HTTP_TIMEOUT_SECONDS:      30,
    KEV_TIMEOUT_SECONDS:       60,
    MAX_RESPONSE_BYTES:        32 << 20,
    OSV_DETAIL_WORKERS:        6,
    FIRST_CHECK_DELAY_SECONDS: 30,
    STALE_COMPONENT_SECONDS:   72 * 60 * 60,
    MAX_REFERENCES:            30,
    MAX_AFFECTED:              60,
    MAX_DETAILS_LENGTH:        8000,
}

// CvesMessageEnum mensajes de error (en ingles, como el resto de la API).
var CvesMessageEnum = struct {
    CVE_X_NOT_FOUND           string
    CVE_ID_IS_REQUIRED        string
    HTTP_X_ANSWERED_X         string
    OSV_QUERY_FAILED_X        string
    OSV_DETAIL_FAILED_X_X     string
    KEV_LIST_IS_EMPTY         string
    VULNERABILITY_X_NOT_SAVED string
}{
    CVE_X_NOT_FOUND:           "cve {0} not found",
    CVE_ID_IS_REQUIRED:        "cve_id is required",
    HTTP_X_ANSWERED_X:         "GET {0} answered {1}",
    OSV_QUERY_FAILED_X:        "osv querybatch failed: {0}",
    OSV_DETAIL_FAILED_X_X:     "osv detail {0} failed: {1}",
    KEV_LIST_IS_EMPTY:         "kev list is empty",
    VULNERABILITY_X_NOT_SAVED: "vulnerability {0} was not saved",
}
