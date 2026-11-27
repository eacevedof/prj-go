package enums

// CveSourceKeyEnum claves de las peticiones y respuestas JSON de las fuentes publicas (las fija cada servicio, no
// nosotros):
//   - OSV: querybatch (queries, package, name, ecosystem, version -> results, vulns) y el detalle /v1/vulns/{id}.
//   - EPSS de FIRST: data[].cve, epss, percentile.
//   - KEV de CISA: vulnerabilities[].cveID, dateAdded.
//   - endoflife.date: latest, eol.
var CveSourceKeyEnum = struct {
    QUERIES           string
    PACKAGE           string
    NAME              string
    ECOSYSTEM         string
    VERSION           string
    RESULTS           string
    VULNS             string
    ID                string
    MODIFIED          string
    PUBLISHED         string
    ALIASES           string
    SUMMARY           string
    DETAILS           string
    SEVERITY          string
    TYPE              string
    SCORE             string
    DATABASE_SPECIFIC string
    AFFECTED          string
    RANGES            string
    EVENTS            string
    INTRODUCED        string
    FIXED             string
    LAST_AFFECTED     string
    REFERENCES        string
    URL               string

    DATA       string
    CVE        string
    EPSS       string
    PERCENTILE string

    VULNERABILITIES string
    KEV_CVE_ID      string
    DATE_ADDED      string

    LATEST string
    EOL    string
}{
    QUERIES:           "queries",
    PACKAGE:           "package",
    NAME:              "name",
    ECOSYSTEM:         "ecosystem",
    VERSION:           "version",
    RESULTS:           "results",
    VULNS:             "vulns",
    ID:                "id",
    MODIFIED:          "modified",
    PUBLISHED:         "published",
    ALIASES:           "aliases",
    SUMMARY:           "summary",
    DETAILS:           "details",
    SEVERITY:          "severity",
    TYPE:              "type",
    SCORE:             "score",
    DATABASE_SPECIFIC: "database_specific",
    AFFECTED:          "affected",
    RANGES:            "ranges",
    EVENTS:            "events",
    INTRODUCED:        "introduced",
    FIXED:             "fixed",
    LAST_AFFECTED:     "last_affected",
    REFERENCES:        "references",
    URL:               "url",

    DATA:       "data",
    CVE:        "cve",
    EPSS:       "epss",
    PERCENTILE: "percentile",

    VULNERABILITIES: "vulnerabilities",
    KEV_CVE_ID:      "cveID",
    DATE_ADDED:      "dateAdded",

    LATEST: "latest",
    EOL:    "eol",
}

// OsvSeverityEnum valores de OSV: el tipo de vector que se calcula (severity[].type) y la gravedad que da
// database_specific.severity cuando no hay vector (MODERATE y MEDIUM son lo mismo).
var OsvSeverityEnum = struct {
    TYPE_CVSS_V3 string
    CRITICAL     string
    HIGH         string
    MODERATE     string
    MEDIUM       string
    LOW          string
}{
    TYPE_CVSS_V3: "CVSS_V3",
    CRITICAL:     "CRITICAL",
    HIGH:         "HIGH",
    MODERATE:     "MODERATE",
    MEDIUM:       "MEDIUM",
    LOW:          "LOW",
}
