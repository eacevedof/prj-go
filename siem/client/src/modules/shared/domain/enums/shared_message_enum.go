package enums

var SharedMessageEnum = struct {
    AN_UNEXPECTED_ERROR_HAS_OCCURRED  string
    FIELDS_VALIDATION_ERRORS          string
    SPOOL_BATCH_X_IS_NOT_VALID_JSON_X string
}{
    AN_UNEXPECTED_ERROR_HAS_OCCURRED:  "An unexpected error has occurred",
    FIELDS_VALIDATION_ERRORS:          "Fields validation errors",
    SPOOL_BATCH_X_IS_NOT_VALID_JSON_X: "Spool batch {0} is not valid json: {1}",
}
