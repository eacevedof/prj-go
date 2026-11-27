package entities

// CveMatchPrimitives una vulnerabilidad que afecta a un producto+version y la version que la arregla.
type CveMatchPrimitives struct {
    VulnerabilityId int
    FixedVersion    string
}
