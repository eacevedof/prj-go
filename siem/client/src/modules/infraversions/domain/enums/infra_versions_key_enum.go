package enums

// INFRA_COMPONENT_EVENT_TYPE el evento de este modulo (EventTypeEnum.INFRA_COMPONENT del backend: mismo valor).
const INFRA_COMPONENT_EVENT_TYPE = "infra_component"

// FULL_REFRESH_SECONDS cada cuanto se reenvia el inventario entero (action present), aunque no cambie nada: asi el
// backend rehace su foto aunque haya perdido eventos.
const FULL_REFRESH_SECONDS = 86400

// VERSION_COMMAND_TIMEOUT_SECONDS lo que puede tardar `<binario> --version` antes de darlo por perdido.
const VERSION_COMMAND_TIMEOUT_SECONDS = 5

// VERSION_COMMAND_MAX_OUTPUT_BYTES de la salida de `--version` solo interesa el principio.
const VERSION_COMMAND_MAX_OUTPUT_BYTES = 4096

// VERSION_COMMAND_WAIT_DELAY_SECONDS tras matar un `--version` que se pasa de tiempo, lo que se espera a que suelte
// stdout/stderr (un hijo suyo puede tenerlos abiertos).
const VERSION_COMMAND_WAIT_DELAY_SECONDS = 1

// InfraComponentAttributeEnum claves de los attributes del evento infra_component (las mismas que el backend:
// InfraComponentAttributeEnum) y de cada componente en state/infra-versions.json.
var InfraComponentAttributeEnum = struct {
    MONITOR_UUID        string
    MONITOR_TYPE        string
    ACTION              string
    IS_INITIAL          string
    ORIGIN              string
    PRODUCT             string
    VERSION             string
    PREVIOUS_VERSION    string
    NAME                string
    IMAGE               string
    EXE                 string
    IS_EXPOSED          string
    PREVIOUS_IS_EXPOSED string
    PORTS               string
    VERSION_SOURCE      string
    IS_UNAVAILABLE      string
}{
    MONITOR_UUID:        "monitor_uuid",
    MONITOR_TYPE:        "monitor_type",
    ACTION:              "action",
    IS_INITIAL:          "is_initial",
    ORIGIN:              "origin",
    PRODUCT:             "product",
    VERSION:             "version",
    PREVIOUS_VERSION:    "previous_version",
    NAME:                "name",
    IMAGE:               "image",
    EXE:                 "exe",
    IS_EXPOSED:          "is_exposed",
    PREVIOUS_IS_EXPOSED: "previous_is_exposed",
    PORTS:               "ports",
    VERSION_SOURCE:      "version_source",
    IS_UNAVAILABLE:      "is_unavailable",
}

// InfraComponentActionEnum que le ha pasado a un componente entre dos pasadas.
//   - detected: no estaba (o es la primera pasada: is_initial).
//   - changed: otra version, o pasa a estar expuesto o deja de estarlo.
//   - removed: ya no esta.
//   - present: sigue igual (solo en el reenvio entero de cada FULL_REFRESH_SECONDS).
var InfraComponentActionEnum = struct {
    DETECTED string
    CHANGED  string
    REMOVED  string
    PRESENT  string
}{
    DETECTED: "detected",
    CHANGED:  "changed",
    REMOVED:  "removed",
    PRESENT:  "present",
}

// InfraComponentOriginEnum de donde sale un componente: un contenedor de Docker, un proceso del host que escucha en un
// puerto, o el propio sistema (distribucion, kernel, motor de Docker).
var InfraComponentOriginEnum = struct {
    DOCKER string
    NATIVE string
    SYSTEM string
}{
    DOCKER: "docker",
    NATIVE: "native",
    SYSTEM: "system",
}

// VersionSourceEnum de donde se ha sacado la version (para saber cuanto fiarse): env:<VARIABLE> de la imagen, la
// etiqueta OCI, el tag de la imagen, la salida de `<binario> --version`, /etc/os-release, el kernel o la API de Docker.
var VersionSourceEnum = struct {
    ENV_PREFIX string
    LABEL      string
    TAG        string
    COMMAND    string
    OS_RELEASE string
    KERNEL     string
    DOCKER_API string
}{
    ENV_PREFIX: "env:",
    LABEL:      "label",
    TAG:        "tag",
    COMMAND:    "command",
    OS_RELEASE: "os-release",
    KERNEL:     "kernel",
    DOCKER_API: "docker-api",
}

// InfraVersionsStateEnum state/infra-versions.json: el inventario de la pasada anterior (para el diff) y cuando fue.
var InfraVersionsStateEnum = struct {
    STATE_FILE     string
    MONITOR_UUID   string
    LAST_RUN_UNIX  string
    LAST_FULL_UNIX string
    IS_UNAVAILABLE string
    COMPONENTS     string
}{
    STATE_FILE:     "infra-versions.json",
    MONITOR_UUID:   "monitor_uuid",
    LAST_RUN_UNIX:  "last_run_unix",
    LAST_FULL_UNIX: "last_full_unix",
    IS_UNAVAILABLE: "is_unavailable",
    COMPONENTS:     "components",
}

// InfraPathEnum lo que se lee del sistema (Linux). /proc es el de connections (ProcPathEnum.PROC_PATH).
var InfraPathEnum = struct {
    OS_RELEASE_PATH  string
    KERNEL_RELEASE   string
    CGROUP_FILE      string
    DOCKER_PROXY_EXE string
}{
    OS_RELEASE_PATH:  "/etc/os-release",
    KERNEL_RELEASE:   "/proc/sys/kernel/osrelease",
    CGROUP_FILE:      "cgroup",
    DOCKER_PROXY_EXE: "docker-proxy",
}

// InfraFormatEnum como se escriben la clave de un componente, sus puertos y el mensaje del evento ({0}... los rellena
// sharedservices.Tr; las partes del mensaje se unen con MESSAGE_PART_SEPARATOR porque Tr recorta los extremos).
//
//   detected nginx 1.27.2 · docker cont-nginx (nginx:1.27-alpine) · exposed 0.0.0.0:80->80/tcp
//   changed mariadb 11.4.2 -> 11.4.3 · docker cont-mariadb (mariadb:11.4) · internal
//   detected openssh 9.2p1 · native sshd (/usr/sbin/sshd) · exposed 0.0.0.0:22/tcp (already there)
var InfraFormatEnum = struct {
    KEY_SEPARATOR          string
    PORTS_SEPARATOR        string
    DOCKER_PORT            string
    NATIVE_PORT            string
    HOST_NETWORK_PORT      string
    UNKNOWN_VERSION        string
    PRODUCT_VERSION        string
    PRODUCT_VERSION_CHANGE string
    ORIGIN_NAME            string
    ORIGIN_NAME_DETAIL     string
    EXPOSED_X              string
    INTERNAL               string
    ALREADY_THERE          string
    X_NOT_AVAILABLE_X      string
    MESSAGE_PART_SEPARATOR string
}{
    KEY_SEPARATOR:          "|",
    PORTS_SEPARATOR:        ", ",
    DOCKER_PORT:            "{0}:{1}->{2}",
    NATIVE_PORT:            "{0}/{1}",
    HOST_NETWORK_PORT:      "host-network",
    UNKNOWN_VERSION:        "?",
    PRODUCT_VERSION:        "{0} {1} {2}",
    PRODUCT_VERSION_CHANGE: "{0} {1} {2} -> {3}",
    ORIGIN_NAME:            "· {0} {1}",
    ORIGIN_NAME_DETAIL:     "· {0} {1} ({2})",
    EXPOSED_X:              "· exposed {0}",
    INTERNAL:               "· internal",
    ALREADY_THERE:          "(already there)",
    X_NOT_AVAILABLE_X:      "{0} not available: {1}",
    MESSAGE_PART_SEPARATOR: " ",
}

// InfraVersionsMessageEnum avisos del modulo (en ingles, como el resto del agente).
var InfraVersionsMessageEnum = struct {
    OS_X_IS_NOT_SUPPORTED                 string
    CANNOT_READ_SOCKETS_X                 string
    DOCKER_UNAVAILABLE_X                  string
    OWNERSHIP_CHECK_IS_NOT_SUPPORTED_ON_X string
    CANNOT_READ_OWNER_OF_X                string
    VERSION_COMMAND_TIMED_OUT_AFTER_X     string

    // avisos de una pasada best-effort (siem-howto §2.8): la pasada sigue, van al resultado y los imprime agent-run
    X_CONTAINERS_NOT_INSPECTED_X     string
    X_PROCESSES_UNREADABLE_CGROUP_X  string
    CANNOT_CHECK_OWNER_OF_X_X        string
    CANNOT_GET_VERSION_OF_X_X        string
    WARNINGS_LIST_SEPARATOR          string
}{
    OS_X_IS_NOT_SUPPORTED:                 "os {0} is not supported yet (only linux)",
    CANNOT_READ_SOCKETS_X:                 "cannot read listening sockets: {0}",
    DOCKER_UNAVAILABLE_X:                  "docker not reachable ({0}): containers kept as in the previous pass",
    OWNERSHIP_CHECK_IS_NOT_SUPPORTED_ON_X: "executable ownership check is not supported on {0}",
    CANNOT_READ_OWNER_OF_X:                "cannot read the owner of {0}",
    VERSION_COMMAND_TIMED_OUT_AFTER_X:     "timed out after {0} s",

    X_CONTAINERS_NOT_INSPECTED_X:    "{0} containers could not be inspected ({1}): kept as in the previous pass",
    X_PROCESSES_UNREADABLE_CGROUP_X: "{0} processes with an unreadable cgroup (pids {1}): left out of native programs, kept as in the previous pass",
    CANNOT_CHECK_OWNER_OF_X_X:       "cannot check the owner of {0}: {1} (version not read)",
    CANNOT_GET_VERSION_OF_X_X:       "cannot get the version of {0}: {1}",
    WARNINGS_LIST_SEPARATOR:         ", ",
}

// InfraComponentChangeKeyEnum claves de InfraComponentChangeEntityFromPrimitives que no son attributes del evento (el
// resto: ACTION, PREVIOUS_VERSION, PREVIOUS_IS_EXPOSED e IS_INITIAL de InfraComponentAttributeEnum).
var InfraComponentChangeKeyEnum = struct {
    // los primitivos del componente (los de InfraComponentEntity.ToPrimitives)
    COMPONENT string
}{
    COMPONENT: "component",
}

// ListeningProgramKeyEnum claves de ListeningProgramEntityFromPrimitives.
var ListeningProgramKeyEnum = struct {
    PID          string
    PROCESS_NAME string
    EXE          string
}{
    PID:          "pid",
    PROCESS_NAME: "process_name",
    EXE:          "exe",
}

// FileOwnershipKeyEnum claves de FileOwnershipEntityFromPrimitives: dueno y permisos de un fichero o directorio.
var FileOwnershipKeyEnum = struct {
    PATH            string
    OWNER_UID       string
    PERMISSIONS     string
    IS_REGULAR_FILE string
    IS_DIR          string
}{
    PATH:            "path",
    OWNER_UID:       "owner_uid",
    PERMISSIONS:     "permissions",
    IS_REGULAR_FILE: "is_regular_file",
    IS_DIR:          "is_dir",
}

// TrustedExecutableEnum un ejecutable que el agente (root) puede lanzar para pedirle la version: el fichero y cada
// directorio hasta / son de root y nadie mas puede escribirlos (si no, un usuario sin privilegios podria poner ahi su
// binario y root lo ejecutaria).
var TrustedExecutableEnum = struct {
    ROOT_UID int
    // dueno desconocido (owner_uid que falta): nunca es root
    UNKNOWN_UID int
    // bits de escritura de grupo (0o020) y otros (0o002)
    GROUP_OTHERS_WRITE_BITS int
}{
    ROOT_UID:                0,
    UNKNOWN_UID:             -1,
    GROUP_OTHERS_WRITE_BITS: 0o022,
}

// OsReleaseKeyEnum /etc/os-release: lineas CLAVE=valor (el valor puede ir entre comillas), # = comentario.
var OsReleaseKeyEnum = struct {
    ID                  string
    VERSION_ID          string
    PRETTY_NAME         string
    COMMENT_PREFIX      string
    KEY_VALUE_SEPARATOR string
    VALUE_QUOTES        string
}{
    ID:                  "ID",
    VERSION_ID:          "VERSION_ID",
    PRETTY_NAME:         "PRETTY_NAME",
    COMMENT_PREFIX:      "#",
    KEY_VALUE_SEPARATOR: "=",
    VALUE_QUOTES:        `"'`,
}

// SystemComponentNameEnum el name de las piezas del sistema que no lo sacan de os-release.
var SystemComponentNameEnum = struct {
    DOCKER_ENGINE string
}{
    DOCKER_ENGINE: "dockerd",
}

// DockerImageEnum como se lee una referencia de imagen ("registry.local:5000/eduardoaf/web:1.2@sha256:...") y la red de
// un contenedor del inspect.
var DockerImageEnum = struct {
    DIGEST_SEPARATOR      string
    IMAGE_ID_PREFIX       string
    TAG_SEPARATOR         string
    PATH_SEPARATOR        string
    REGISTRY_MARKS        string
    LOCALHOST_REGISTRY    string
    OFFICIAL_IMAGE_PREFIX string
    ENV_SEPARATOR         string
    HOST_NETWORK_MODE     string
    ANY_IPV4              string
    IPV6_SEPARATOR        string
    IPV6_OPEN             string
    IPV6_CLOSE            string
}{
    DIGEST_SEPARATOR:      "@",
    IMAGE_ID_PREFIX:       "sha256:",
    TAG_SEPARATOR:         ":",
    PATH_SEPARATOR:        "/",
    REGISTRY_MARKS:        ".:",
    LOCALHOST_REGISTRY:    "localhost",
    OFFICIAL_IMAGE_PREFIX: "library/",
    ENV_SEPARATOR:         "=",
    HOST_NETWORK_MODE:     "host",
    ANY_IPV4:              "0.0.0.0",
    IPV6_SEPARATOR:        ":",
    IPV6_OPEN:             "[",
    IPV6_CLOSE:            "]",
}

// NativeProgramRuleKeyEnum claves de NativeProgramRuleEntityFromPrimitives.
var NativeProgramRuleKeyEnum = struct {
    PRODUCT string
    ARGS    string
}{
    PRODUCT: "product",
    ARGS:    "args",
}

// VersionPatternEnum las regex con las que VersionTextParser saca una version de un texto (las compila en GetInstance).
var VersionPatternEnum = struct {
    // 1.27.2 · 9.2p1 (OpenSSH) · 10.11.6 de "10.11.6-MariaDB-0+deb12u1" · 21.0.2 de "jdk-21.0.2+13"
    DOTTED_VERSION string
    // tag de imagen: v3.1.2 · 11.4 · 16 · 1.27-alpine (se queda con 1.27); latest o alpine no son una version
    TAG_VERSION string
}{
    DOTTED_VERSION: `\d+(?:\.\d+)+(?:p\d+)?`,
    TAG_VERSION:    `^v?(\d+(?:\.\d+)*)`,
}
