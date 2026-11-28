package enums

// TcpStateEnum los estados de include/net/tcp_states.h tal como los pinta el agente (columna "st" de /proc/net/tcp,
// en hex, traducida con TcpStateByHex).
var TcpStateEnum = struct {
    ESTABLISHED  string
    SYN_SENT     string
    SYN_RECV     string
    FIN_WAIT1    string
    FIN_WAIT2    string
    TIME_WAIT    string
    CLOSE        string
    CLOSE_WAIT   string
    LAST_ACK     string
    LISTEN       string
    CLOSING      string
    NEW_SYN_RECV string
    // UDP no tiene estados: "07" (CLOSE) en un socket udp es un socket abierto sin conectar, "01" uno conectado
    UNCONN string
}{
    ESTABLISHED:  "ESTABLISHED",
    SYN_SENT:     "SYN_SENT",
    SYN_RECV:     "SYN_RECV",
    FIN_WAIT1:    "FIN_WAIT1",
    FIN_WAIT2:    "FIN_WAIT2",
    TIME_WAIT:    "TIME_WAIT",
    CLOSE:        "CLOSE",
    CLOSE_WAIT:   "CLOSE_WAIT",
    LAST_ACK:     "LAST_ACK",
    LISTEN:       "LISTEN",
    CLOSING:      "CLOSING",
    NEW_SYN_RECV: "NEW_SYN_RECV",
    UNCONN:       "UNCONN",
}

// TcpStateByHex "01" -> ESTABLISHED: el codigo hex de la columna "st" y su estado. Un valor que no esta aqui se
// muestra tal cual (hex).
var TcpStateByHex = map[string]string{
    "01": TcpStateEnum.ESTABLISHED,
    "02": TcpStateEnum.SYN_SENT,
    "03": TcpStateEnum.SYN_RECV,
    "04": TcpStateEnum.FIN_WAIT1,
    "05": TcpStateEnum.FIN_WAIT2,
    "06": TcpStateEnum.TIME_WAIT,
    "07": TcpStateEnum.CLOSE,
    "08": TcpStateEnum.CLOSE_WAIT,
    "09": TcpStateEnum.LAST_ACK,
    "0A": TcpStateEnum.LISTEN,
    "0B": TcpStateEnum.CLOSING,
    "0C": TcpStateEnum.NEW_SYN_RECV,
}
