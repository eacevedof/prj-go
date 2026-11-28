package enums

// ShipperLimitEnum topes del envio al backend.
var ShipperLimitEnum = struct {
    // lotes como mucho por pasada (--max_batches sin valor o < 1)
    MAX_BATCHES_DEFAULT int
    // del cuerpo de una respuesta inesperada solo va al error este principio
    RESPONSE_BODY_MAX_LENGTH_IN_ERROR int
}{
    MAX_BATCHES_DEFAULT:               20,
    RESPONSE_BODY_MAX_LENGTH_IN_ERROR: 300,
}
