package entities

// EndOfLifeStatusPrimitives lo que se sabe del soporte de la rama de una version: isEol nil = no se sabe.
type EndOfLifeStatusPrimitives struct {
    IsEol         *bool
    EolDate       string
    LatestVersion string
}
