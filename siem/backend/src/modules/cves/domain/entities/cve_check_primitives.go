package entities

// CveCheckPrimitives el resultado de mirar un producto+version (app_cve_checks). isEol nil = no se sabe.
type CveCheckPrimitives struct {
    Product       string
    Version       string
    OsvPackage    string
    IsSupported   bool
    IsEol         *bool
    EolDate       string
    LatestVersion string
    CheckedAt     string
    LastError     string
}
