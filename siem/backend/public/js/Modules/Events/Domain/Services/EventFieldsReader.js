import { EventFilterFieldEnum } from "/js/Modules/Events/Domain/Enums/EventFilterFieldEnum.js";
import { EventsKeyEnum } from "/js/Modules/Events/Domain/Enums/EventsKeyEnum.js";

const ATTRIBUTES_PREFIX = "attributes.";
// campos que son una fecha UTC (la vista los formatea)
const DATE_FIELDS = Object.freeze([EventsKeyEnum.OCCURRED_AT, EventsKeyEnum.RECEIVED_AT]);
// campos del desplegable que juntan nombre y uuid (tambien son el id de su columna elegida en el hash)
const FIELD_PROJECT = "project";
const FIELD_AGENT = "agent";
// en una columna del listado, de proyecto y agente basta el nombre (en el desplegable va tambien el uuid)
const COLUMN_NAME_FIELDS = Object.freeze({ [FIELD_PROJECT]: EventsKeyEnum.PROJECT_NAME, [FIELD_AGENT]: EventsKeyEnum.AGENT_NAME });

/**
 * Los campos de un evento tal como se enseñan: el desplegable de una fila los lista todos (los filtrables con su campo
 * y valor de filtro) y las columnas elegidas del listado leen de aqui su valor. Un attribute es "attributes.<clave>";
 * los que son objeto o lista van como JSON. Funciones puras: sin DOM.
 */
export class EventFieldsReader {

    /**
     * @returns {EventFieldsReader}
     */
    static getInstance() {
        return new EventFieldsReader();
    }

    /**
     * @param {Object} event uno de GET /api/v1/events
     * @returns {{field: string, value: string, filterField: string, filterValue: string, isDate: boolean}[]} sin los vacios;
     *   primero los del evento y luego sus attributes por orden alfabetico
     */
    getFieldRows(event) {
        const rows = [
            this.#getRow(EventsKeyEnum.EVENT_ID, event[EventsKeyEnum.EVENT_ID]),
            this.#getRow(EventsKeyEnum.OCCURRED_AT, event[EventsKeyEnum.OCCURRED_AT]),
            this.#getRow(EventsKeyEnum.RECEIVED_AT, event[EventsKeyEnum.RECEIVED_AT]),
            this.#getRow(EventsKeyEnum.SEVERITY, event[EventsKeyEnum.SEVERITY], EventFilterFieldEnum.SEVERITY, event[EventsKeyEnum.SEVERITY]),
            this.#getRow(EventsKeyEnum.EVENT_TYPE, event[EventsKeyEnum.EVENT_TYPE], EventFilterFieldEnum.EVENT_TYPE, event[EventsKeyEnum.EVENT_TYPE]),
            this.#getRow(EventsKeyEnum.SOURCE_TYPE, event[EventsKeyEnum.SOURCE_TYPE], EventFilterFieldEnum.SOURCE_TYPE, event[EventsKeyEnum.SOURCE_TYPE]),
            this.#getRow(EventsKeyEnum.SOURCE_NAME, event[EventsKeyEnum.SOURCE_NAME], EventFilterFieldEnum.SOURCE_NAME, event[EventsKeyEnum.SOURCE_NAME]),
            this.#getRow(FIELD_PROJECT, `${event[EventsKeyEnum.PROJECT_NAME] ?? ""} (${event[EventsKeyEnum.PROJECT_UUID] ?? ""})`, EventFilterFieldEnum.PROJECT_UUID, event[EventsKeyEnum.PROJECT_UUID]),
            this.#getRow(FIELD_AGENT, `${event[EventsKeyEnum.AGENT_NAME] ?? ""} (${event[EventsKeyEnum.AGENT_UUID] ?? ""})`, EventFilterFieldEnum.AGENT_UUID, event[EventsKeyEnum.AGENT_UUID]),
            this.#getRow(EventsKeyEnum.FILE_PATH, event[EventsKeyEnum.FILE_PATH]),
            this.#getRow(EventsKeyEnum.EXIT_CODE, event[EventsKeyEnum.EXIT_CODE]),
            this.#getRow(EventsKeyEnum.DURATION_MS, event[EventsKeyEnum.DURATION_MS]),
            this.#getRow(EventsKeyEnum.MESSAGE, event[EventsKeyEnum.MESSAGE]),
        ];
        const eventAttributes = event[EventsKeyEnum.ATTRIBUTES];
        const attributes = eventAttributes && typeof eventAttributes === "object" ? eventAttributes : {};
        Object.keys(attributes).sort().forEach((key) => rows.push(this.#getRow(`${ATTRIBUTES_PREFIX}${key}`, attributes[key])));
        return rows.filter((row) => row.value !== "");
    }

    /**
     * El valor de una columna elegida del listado ("" si el evento no tiene ese campo).
     * @param {Object} event
     * @param {string} column
     * @returns {{value: string, isDate: boolean}}
     */
    getColumnValue(event, column) {
        if (COLUMN_NAME_FIELDS[column]) {
            return { value: this.#getText(event[COLUMN_NAME_FIELDS[column]]), isDate: false };
        }
        const row = this.getFieldRows(event).find((fieldRow) => fieldRow.field === column);
        return { value: row?.value ?? "", isDate: row?.isDate ?? false };
    }

    #getRow(field, rawValue, filterField = "", filterValue = "") {
        return {
            field,
            value: this.#getText(rawValue),
            filterField: filterValue === null || filterValue === undefined || filterValue === "" ? "" : filterField,
            filterValue: this.#getText(filterValue),
            isDate: DATE_FIELDS.includes(field),
        };
    }

    #getText(rawValue) {
        if (rawValue === null || rawValue === undefined) return "";
        return typeof rawValue === "object" ? JSON.stringify(rawValue) : String(rawValue);
    }
}
