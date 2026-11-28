package enums

// DownloadsConstantsEnum carpeta publica de los binarios del siem-client y separador de sus urls (la ruta de ingesta
// del .env de un agente esta en sharedenums.ApiRouteEnum).
var DownloadsConstantsEnum = struct {
    DOWNLOADS_FOLDER   string
    URL_SEPARATOR      string
    HIDDEN_FILE_PREFIX string
}{
    DOWNLOADS_FOLDER: "downloads",
    URL_SEPARATOR:    "/",
    // .gitkeep y demas ocultos no se listan
    HIDDEN_FILE_PREFIX: ".",
}
