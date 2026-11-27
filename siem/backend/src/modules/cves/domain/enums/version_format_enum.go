package enums

// VersionFormatEnum la forma de una version de producto: v delante opcional (v1.27.2), lo que va tras el guion es del
// empaquetado (1.27.2-debian-12-r3) y los numeros van separados por punto.
var VersionFormatEnum = struct {
    PREFIX            string
    PACKAGE_SEPARATOR string
    PART_SEPARATOR    string
}{
    PREFIX:            "v",
    PACKAGE_SEPARATOR: "-",
    PART_SEPARATOR:    ".",
}
