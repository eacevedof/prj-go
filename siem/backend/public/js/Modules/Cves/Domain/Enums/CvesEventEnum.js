export const CvesEventEnum = Object.freeze({
    // {filters: {cveText, cveSeverity, isOnlyWithCves, isOnlyExposed}}: cambio un filtro del listado (en el front)
    CVES_FILTERS_CHANGED: "cves.cves-filters-changed",
    // {components}: llego el inventario (ListCvesController); FilterCvesController pinta la tabla
    CVES_LISTED: "cves.cves-listed",
});
