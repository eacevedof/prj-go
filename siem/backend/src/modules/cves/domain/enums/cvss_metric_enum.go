package enums

// CvssMetricEnum la forma de un vector CVSS v3.x ("CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"): su prefijo, los
// separadores, las metricas base y los dos valores del ambito (S:U sin cambio, S:C con cambio).
var CvssMetricEnum = struct {
    VECTOR_V3_PREFIX string
    PART_SEPARATOR   string
    VALUE_SEPARATOR  string

    ATTACK_VECTOR       string
    ATTACK_COMPLEXITY   string
    PRIVILEGES_REQUIRED string
    USER_INTERACTION    string
    SCOPE               string
    CONFIDENTIALITY     string
    INTEGRITY           string
    AVAILABILITY        string

    SCOPE_UNCHANGED string
    SCOPE_CHANGED   string
}{
    VECTOR_V3_PREFIX: "CVSS:3",
    PART_SEPARATOR:   "/",
    VALUE_SEPARATOR:  ":",

    ATTACK_VECTOR:       "AV",
    ATTACK_COMPLEXITY:   "AC",
    PRIVILEGES_REQUIRED: "PR",
    USER_INTERACTION:    "UI",
    SCOPE:               "S",
    CONFIDENTIALITY:     "C",
    INTEGRITY:           "I",
    AVAILABILITY:        "A",

    SCOPE_UNCHANGED: "U",
    SCOPE_CHANGED:   "C",
}
