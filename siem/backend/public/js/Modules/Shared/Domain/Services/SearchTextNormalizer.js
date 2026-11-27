/**
 * Texto de un buscador del front listo para comparar: sin tildes ni mayusculas ("Producción" -> "produccion"), para que
 * "produccion" encuentre "Producción". Lo usan el selector de proyecto del menu y el filtro de monitores.
 */
export class SearchTextNormalizer {

    /**
     * @returns {SearchTextNormalizer}
     */
    static getInstance() {
        return new SearchTextNormalizer();
    }

    /**
     * @param {string} text
     * @returns {string}
     */
    getNormalized(text) {
        return String(text ?? "").normalize("NFD").replace(/\p{Diacritic}/gu, "").toLowerCase().trim();
    }
}
