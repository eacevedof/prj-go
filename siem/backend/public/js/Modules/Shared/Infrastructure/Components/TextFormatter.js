/**
 * Rellena los huecos {0}, {1}... de un texto de un *TextEnum (igual que config.Tr en el backend). Sin escapar: quien
 * lo pinte en innerHTML lo escapa con Htmler.
 */
export class TextFormatter {

    /**
     * @returns {TextFormatter}
     */
    static getInstance() {
        return new TextFormatter();
    }

    /**
     * @param {string} text con huecos {0}, {1}...
     * @param {...*} values en el orden de los huecos
     * @returns {string}
     */
    getFormatted(text, ...values) {
        return String(text ?? "").replace(/\{(\d+)\}/g, (hole, position) => String(values[Number(position)] ?? hole));
    }

    /**
     * "Web 01 Producción" -> "web-01-produccion": minusculas sin tildes, espacios a "-", fuera lo que no sea letra,
     * digito, ".", "_" o "-", y sin "-" repetidos. Mientras se escribe, deja un "-" final (el de un espacio recien
     * tecleado) para que se pueda seguir con la palabra siguiente.
     * @param {string} text
     * @returns {string}
     */
    getSlug(text) {
        return String(text ?? "")
            .normalize("NFD").replace(/\p{Diacritic}/gu, "")
            .toLowerCase()
            .replace(/\s+/g, "-")
            .replace(/[^a-z0-9._-]/g, "")
            .replace(/-{2,}/g, "-")
            .replace(/^-+/, "");
    }
}
