package enums

// CollectorsLimitEnum topes de los colectores de ficheros y comandos.
var CollectorsLimitEnum = struct {
    // por fichero y pasada: un log enorme (o start_at=beginning) se va leyendo en varias pasadas sin cargarlo entero
    MAX_BYTES_PER_FILE_PER_ROUND int
    // el backend guarda hasta 8000 caracteres por mensaje: mandar mas es gastar red
    MESSAGE_MAX_LENGTH int
    // el exit_code de un comando que no llega a arrancar
    CANNOT_START_EXIT_CODE int
}{
    MAX_BYTES_PER_FILE_PER_ROUND: 1 << 20,
    MESSAGE_MAX_LENGTH:           8000,
    CANNOT_START_EXIT_CODE:       -1,
}
