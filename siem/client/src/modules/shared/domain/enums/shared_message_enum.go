package enums

var SharedMessageEnum = struct {
    AN_UNEXPECTED_ERROR_HAS_OCCURRED  string
    SPOOL_BATCH_X_IS_NOT_VALID_JSON_X string
    NO_COMMAND_FOUND_FOR_ALIAS_X      string
}{
    AN_UNEXPECTED_ERROR_HAS_OCCURRED:  "An unexpected error has occurred",
    SPOOL_BATCH_X_IS_NOT_VALID_JSON_X: "Spool batch {0} is not valid json: {1}",
    NO_COMMAND_FOUND_FOR_ALIAS_X:      "No command found for alias {0}",
}
