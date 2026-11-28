# changelog — siem-client

La versión es `appVersion` en `src/modules/shared/infrastructure/repositories/configuration/environment_reader_raw_repository.go`
(la muestran `version` y `help`, viaja al backend en cada envío y da nombre a los binarios de `make dist`). Lo más nuevo
arriba.

## 0.6.39 — 2026-11-28

refactor: DockerSocketClient pasa a DockerSocketRequester [id 34]

Componente con nombre de agente (-er), como el resto. Fichero docker_socket_requester.go.

## 0.6.38 — 2026-11-28

refactor: CollectFileLines guarda en el spool con EventsSpoolerTrait y docker usa CollectorsLimitEnum.MESSAGE_MAX_LENGTH [id 23]

El bucle de lotes de CollectFileLinesService era el mismo que el de EventsSpoolerTrait. El tope de 8000 caracteres del mensaje estaba repetido en DockerLimitEnum.

## 0.6.37 — 2026-11-28

refactor: el hostname para no leer el log del propio contenedor llega en CollectContainerLogsDto [id 28]

CollectContainerLogsService deja de llamar a os.Hostname: el comando (agent-run y docker-collect) lo pasa en el DTO con AbstractConsoleCommand.GetServerNameOrEmpty (ServerIdentifier; si el sistema no lo da, vacio = no se sabe).

## 0.6.36 — 2026-11-28

refactor: DockerEngineReaderSocketRepository para el socket y la version del motor [id 31]

IsSocketPresent y GetEngineVersion salen de ContainersReaderSocketRepository a su propio repo; los usa CollectInfraVersionsService.

## 0.6.35 — 2026-11-28

refactor: fallos parciales de los colectores de Docker anotados en el resultado [id 26]

Logs y stats que no se pueden leer, y un cursor de eventos ilegible, van a warnings (DockerMessageEnum) en el resultado de docker-collect; las lineas de GET /events que no son JSON se cuentan (invalid_event_lines). La pasada sigue (siem-howto 2.8).

## 0.6.34 — 2026-11-28

refactor: guardado de eventos en el spool por lotes en un solo sitio [id 23]

collectors/infrastructure/traits/events_spooler_trait.go (EventsSpoolerTrait.SaveEventsInSpool) sustituye los bucles de lotes de DockerCollectorTrait, CollectInfraVersionsService, CollectHostMetricsService y CollectConnectionChangesService. El formato %d.%09d ya va en DockerApiQueryEnum.UNIX_WITH_NANOS (id 20).

## 0.6.33 — 2026-11-28

refactor: sin argumentos flag en GetCpuSample y GetContainerLogLineEntities [id 22]

HostMetricSampleBuilder: GetCpuSample(usagePercent) y GetCpuSampleWithLoadAverages (compone la anterior). DockerLogStreamParser: GetTtyContainerLogLineEntities y GetMultiplexedContainerLogLineEntities; elige CollectContainerLogsService. La lectura de /proc/loadavg (bloqueado 37) no cambia.

## 0.6.32 — 2026-11-28

refactor: numeros y cadenas magicos de docker, hostmetrics y connections a enums [id 20]

docker: DockerLimitEnum, DockerApiQueryEnum (+ DockerApiPathEnum.EVENTS), DockerDaemonEventKeyEnum/DockerDaemonEventEnum, DockerStatsKeyEnum, DockerLogStreamEnum, DockerFormatEnum y las opciones/claves de docker-collect. hostmetrics: HostMetricsPathEnum, ProcStatEnum, ProcMeminfoEnum, ProcNetDevEnum, NvidiaSmiEnum, HostMetricLimitEnum, HostMetricFormatEnum, HostMetricsCommandOptionEnum. connections: DirectionSortOrderEnum y ConnectionsCommandOptionEnum. infraversions: TrustedExecutableEnum.UNKNOWN_UID (-1). inspectMaxAge no se toca (cache, bloqueado 48).

## 0.6.31 — 2026-11-28

refactor: funciones de paquete de hostmetrics y docker como metodos de instancia [id 19]

getRounded pasa a MetricValueRounder (lo inyectan los calculadores y el parser de nvidia-smi; GpuStat lleva MemoryPercent calculado por el parser); getFloat de CollectHostMetricsService y CollectContainerStatsService, getMap/getNumber/getRounded de ContainerStatsCalculator y getUnixWithNanos de DaemonEventsReaderSocketRepository, como metodos.

## 0.6.30 — 2026-11-28

refactor: canHaveNewLines en CollectContainerLogsService [ids 6, 7]

mayHaveNewLines devuelve un booleano: prefijo can. De paso el orden de imports del fichero (agentconfig en su grupo, Enum antes que Entity).

## 0.6.29 — 2026-11-28

refactor: orden de imports y de campos de instancia en hostmetrics y docker [ids 7, 8]

Imports por grupos (shared, agentconfig, modulo propio; Enum antes que Entity) en collect_docker_command, collect_host_metrics_command, host_metric_sample_builder, collect_container_states_service y los tests connection_changes_detector y host_metric_event_builder. Campos: shared primero, luego collectors y el modulo (repos antes que servicios) en CollectHostMetricsService y DockerCollectorTrait.

## 0.6.28 — 2026-11-28

refactor: nombres semanticos en docker, infraversions y los tests de mis modulos [id 11]

docker_event_builder details -> stateDetails/messageDetails; previous -> previousContainerState (container_changes_detector, collect_container_states_service); infra_component_entity items -> rawPorts (getSortedPorts); en los tests event/filtered/detector/parser/changes... por el nombre del concepto (hostMetricEvent, filteredConnectionEntities, connectionChangesDetector...).

## 0.6.27 — 2026-11-28

refactor: constantes sueltas de hostmetrics y connections como enums con forma de struct [id 17]

HOST_METRIC_EVENT_TYPE -> HostMetricEventTypeEnum.HOST_METRIC, UNKNOWN_PROCESS -> ProcessNameEnum.UNKNOWN, NET_CONNECTION_EVENT_TYPE -> ConnectionEventTypeEnum.NET_CONNECTION; TcpStateByHex deja de repetir literales (valores de TcpStateEnum, que tiene ya todos los estados). De paso los comentarios config.Tr -> sharedservices.Tr (connections_key_enum, docker_key_enum).

## 0.6.26 — 2026-11-28

refactor: trim de los textos al construir las entidades de docker y hostmetrics [id 12]

ContainerChangeEntity (changeKind, previousStatus, previousHealth), ContainerEntityFromStatePrimitives (containerId), ContainerLogLineEntity (solo stream: el texto del log no se recorta, bloqueado 53) y HostMetricSampleEntity (unit, message).

## 0.6.25 — 2026-11-28

refactor: mensajes de error de hostmetrics en HostMetricsMessageEnum [id 10]

Los errores literales de CpuUsageCalculator, MemoryUsageCalculator, disk_usage_statfs_other y GpuStatsReaderShellRepository, y el "not available" de HostMetricEventBuilder, pasan a HostMetricsMessageEnum con sharedservices.Tr (X_NOT_AVAILABLE_X como en connections e infraversions).

## 0.6.24 — 2026-11-28

refactor: la clave attributes de los eventos de Docker sale de CollectorsKeyEnum [id 9]

docker_event_builder.go repetia "attributes" en una constante propia (ATTRIBUTES_KEY): ahora usa CollectorsKeyEnum.ATTRIBUTES, como el resto de colectores.

## 0.6.23 — 2026-11-28

refactor: DockerLogStreamParser.isMultiplexed privado [id 4]

Solo lo usa el propio parser (docker_log_stream_parser.go).

## 0.6.22 — 2026-11-28

fix: un contenedor sin muestra de stats conserva su ultima cpu para el delta siguiente [id 67]

Si GetContainerRawStats fallaba, su medida anterior no pasaba a nextCpuById y la siguiente muestra salia sin % de cpu. Ahora se copia, como ya se hacia con los contenedores no inspeccionados (collect_container_stats_service.go).

## 0.6.21 — 2026-11-28

fix: containers_read de docker-collect no cuenta los logs que no se han podido leer [id 66]

getContainerLogEvents se tragaba el error de GetContainerLogsBody y el contenedor contaba como leido. Ahora devuelve el error y el servicio salta el contenedor (conserva su cursor) sin contarlo (collect_container_logs_service.go).

## 0.6.20 — 2026-11-28

fix: los eventos del daemon de Docker no se pierden si la respuesta no se lee entera [id 58]

DaemonEventsReaderSocketRepository devolvia lo leido aunque scanner.Err() fallase (linea mayor que el buffer): el servicio avanzaba since y los eventos de detras se perdian. Ahora devuelve el error y CollectDaemonEventsService no guarda el since.

## 0.6.19 — 2026-11-28

test: test del validador fuera de docker_config_entity_test; imports y nombres de los tests de agentconfig [ids 7, 11]

El test de Docker del validador vive ya en agent_config_validator_test.go.

## 0.6.18 — 2026-11-28

refactor: funciones de paquete de las entidades de config a EntityPrimitivesSanitizer y metodo de DockerConfigEntity [id 19]

entity_defaults.go pasa a entity_primitives_sanitizer.go (GetIntOrDefault, GetStringOrDefault, GetTrimmed, GetBoolOrTrue, GetTrimmedStrings); isMatchingAnyPattern pasa a metodo (sin tocar el path.Match bloqueado).

## 0.6.17 — 2026-11-28

refactor: RemoteConfigParser con mensajes y rutas en enums [ids 10, 11, 20]

AgentConfigMessageEnum.REMOTE_RESPONSE_*, RemoteConfigPathEnum (sufijos, separadores) y data->remoteConfigData. Mismo comportamiento.

## 0.6.16 — 2026-11-28

refactor: AgentConfigLoaderTrait con colaboradores cableados y sin argumentos flag en trait y validador [ids 8, 11, 14, 22]

Validador, merger y parser como campos del trait; getLocalAgentConfigEntityOrNil y la decision 404/vacia en GetValid; GetErrors (exige algo que vigilar) y GetErrorsWithRemoteConfig sin bool. Tests de agentconfig con nombres semanticos y el test del validador movido desde docker_config_entity_test.

## 0.6.15 — 2026-11-28

refactor: consola y bucle del agente: AgentStepEnum compartido, resumen calculado en CheckAgentConfigResultDto, excepciones shared en domain [ids 7, 9, 10, 11, 13, 20, 21, 29, 32, 33]

AgentStepEnum lo leen run_agent_command y console/commands.go; AgentLimitEnum; HELP_COMMAND_ALIAS; os.Exit con EXIT_CODE_INFRASTRUCTURE_ERROR; NO_COMMAND_FOUND_FOR_ALIAS_X. CheckAgentConfigResultDto trae app, version, cuentas y flags ya calculados por el servicio. InterfaceException a shared/domain/exceptions; FieldsException y FIELDS_VALIDATION_ERRORS borrados. PrintResult(resultPrimitives) sale con 2 si Encode falla.

## 0.6.14 — 2026-11-28

refactor: shipper y logs: ServerIdentifier con errores, Logger sin configuracion, LogTrait con enums y colores [ids 2, 9, 10, 19, 20, 24, 25]

ServerIdentifier devuelve (valor, error); el shipper los propaga y LogTrait cae al nombre o a ?. Logger ya no lee configuration (la ruta la pasa quien llama). LogTrait: LogEnum, CONSOLE_DATE_TIME, CliColorTrait y getMixedAsString como metodo. Shipper: s.sendSpooledEventsDto, ExceptionEnum CODE_ACCEPTED/BAD_REQUEST/UNAUTHORIZED, ShipperLimitEnum, ShipperBatchEnum, BACKEND_REJECTED_BATCH, UserAgentEnum, comentario sharedservices.Tr.

## 0.6.13 — 2026-11-28

refactor: spool, estado y .env con enums; errores del .env y de Setenv propagados [ids 13, 20]

SpoolEnum y StateEnum (extensiones, .tmp, permisos), AppEnvFlagEnum (on/off del .env, sin ParseBool con _), y AppbootLoadenv devuelve los errores de Setenv, de un .env que existe y no se lee, y del scanner (sin .env sigue siendo opcional). Ficheros: repos de spool y estado, environment_reader_raw_repository.go, core/config/global.go.

## 0.6.12 — 2026-11-28

refactor: componentes jsonposter, shellrunner y dockersocket con constantes privadas del paquete [ids 10, 20]

Cabeceras, shell, codigos y tiempos en const del paquete (un componente no importa codigo de la app); el error de dockersocket sale de una constante. Sin cambios de comportamiento.

## 0.6.11 — 2026-11-28

refactor: colectores de ficheros y comandos con enums de limites y mensajes, sin argumentos flag [ids 7, 8, 10, 20, 22]

CollectorsLimitEnum y CollectorsMessageEnum en vez de consts y literales; getStartOffset/getStartOffsetAtEnd y GetFilePathsByPattern/GetFilePathsByPatternRecursively en vez de bool; orden de campos. Ficheros: collect_file_lines_service.go, run_due_commands_service.go, collected_event_builder.go, watched_files_reader_disk_repository.go.

## 0.6.10 — 2026-11-28

refactor: orden de imports y de campos en commands, repo de shell y SyncRemoteConfigService [ids 7, 8]

Shared primero, luego agentconfig y el modulo propio; campos: componentes y repos shared antes que los del modulo. Sin cambios de comportamiento.

## 0.6.9 — 2026-11-28

refactor: booleanos y CQS de los colores de consola; claves sin uso fuera de AgentConfigKeyEnum [ids 3, 6]

colorsEnabled->areColorsEnabled, enabled->isVirtualTerminalEnabled, paint->getPainted; AgentConfigKeyEnum sin las 10 claves que nadie lee. Ficheros: console_colors.go, console_vt_windows.go, cli_color_trait.go, agent_config_key_enum.go.

## 0.6.8 — 2026-11-28

fix: sin config_hash la config remota se compara por contenido y no cuenta como cambiada en cada pasada [id 71]

Con config_hash vacio isChanged era siempre true: se reescribia state/remote-config.json y se avisaba 'updated' cada 60 s. La regla pasa a RemoteConfigParser.IsRemoteConfigChanged (hash si lo hay; si no, los monitores) con su test. Ficheros: sync_remote_config_service.go, remote_config_parser.go, remote_config_test.go.

## 0.6.7 — 2026-11-28

fix: DockerConfigEntity.ToPrimitives devuelve copias, no punteros a sus campos privados [id 70]

Los *bool y los slices de patrones apuntaban a la entidad: quien tocaba los primitivos cambiaba la entidad. Fichero: docker_config_entity.go.

## 0.6.6 — 2026-11-28

fix: DoesConfigFileExist devuelve (bool, error) y solo ErrNotExist es ausencia [id 69]

Un os.Stat con EACCES contaba como 'no existe': con config remota el agente arrancaba con una config local vacia en silencio. Ahora el error se propaga desde AgentConfigLoaderTrait. Ficheros: agent_config_reader_json_repository.go, agent_config_loader_trait.go.

## 0.6.5 — 2026-11-28

fix: agent-run avisa si la config deja de valer al repasar los avisos de los monitores remotos [id 68]

printRemoteMonitorsWarnings descartaba el error de CheckAgentConfigService: con siem-client.json roto con el agente en marcha no se decia nada. Ahora pasa por printStepError (paso config-monitors), como el resto de pasos. Fichero: run_agent_command.go.

## 0.6.4 — 2026-11-28

fix: el shipper solo aparta como rejected un lote que no es JSON valido; un fallo de lectura del disco se propaga [id 57]

Antes cualquier error al leer un lote del spool lo renombraba a .rejected y se perdia (un EACCES o un disco lleno momentaneo). Ahora el repo distingue: JSON invalido = SpoolException (se aparta) y E/S = error tal cual (para la pasada, el lote sigue). Ficheros: spool_reader_disk_repository.go, send_spooled_events_service.go, shared/domain/exceptions/spool_exception.go, SharedMessageEnum.

## 0.6.3 — 2026-11-28

Menos CPU en Docker: el `inspect` de cada contenedor se cachea mientras corre `agent-run`.

1. Antes, cada pasada (cada `collect_interval_seconds`) pedía la lista y el `inspect` de **todos** los contenedores dos
   veces (estados y logs; tres con el inventario): con 17 contenedores, 34 JSON grandes que decodificar cada 3 s.
2. Ahora la lista se pide igual, pero el `inspect` solo se repite si cambia `State` o `Status` del resumen (arranque,
   parada, reinicio, health) o han pasado 60 s (`inspectMaxAge`). Un inspect que falla no se cachea.
3. Medido (mismo agente aislado, 17 contenedores, pasada cada 3 s, 30 s): sin caché 8,5 % de un núcleo, con caché 2,0 %.

## 0.6.2 — 2026-11-27

Segundo repaso `/c-ddd` de la rama: seguridad, pasadas best-effort y DDD.

1. **Seguridad**: un proceso cuyo `/proc/<pid>/cgroup` no se puede leer ya no cuenta como del host (antes sí, y el
   agente podía lanzar `--version` sobre la ruta de un binario de un contenedor). Queda fuera de los nativos, se avisa
   (`warnings`) y su pieza sigue como en la pasada anterior; uno que ya ha terminado sale sin aviso.
2. **Sin bajas falsas**: un contenedor que no se deja inspeccionar ya no sale como `removed` (y luego `detected`): sus
   piezas siguen como en la pasada anterior, con aviso. Lo mismo en los colectores de Docker: `docker_state` no da de
   baja al omitido y conserva su estado (`skipped_containers` en el resultado), los logs conservan su cursor (sin él se
   repetían líneas) y las stats su última cpu.
3. **Errores anotados, nunca ignorados** (siem-howto §2.8): un `--version` que no arranca o se pasa de tiempo y un
   dueño del ejecutable que no se puede comprobar van a `warnings` del resultado de `infra-versions-collect`; `agent-run`
   los imprime cuando cambian. Un código de salida distinto de 0 sigue valiendo (lo que cuenta es el texto).
4. **`is_docker_included` / `is_native_included`**: un `"false"` o `"0"` de texto ya no se lee como `true`.
5. **DDD**: `ProductEnum` pasa a `InfraProductEnum`; reglas del inventario a dominio (`IsDockerManaged`,
   `PreviousInfraComponentsSelector`, `InfraFullRefreshScheduler`, `ExposedComponentsCounter`); regex compiladas en
   `GetInstance` desde enums (`VersionPatternEnum`, `AgentConfigPatternEnum`); rangos y valores por defecto de la config
   en `AgentConfigLimitEnum` y `AgentConfigDefaultEnum`; textos y claves sueltos a sus enums (mensajes del bucle del
   agente en `AgentMessageEnum` con `Tr`, avisos de métricas y de la config remota); formatos de fecha en
   `DateTimeFormatEnum`; funciones de paquete pasadas a métodos; orden de imports; comentarios desfasados. Sin cambios en
   lo que se envía al backend.

## 0.6.1 — 2026-11-27

Repaso `/c-ddd` de la rama: seguridad, errores y DDD.

1. **Seguridad**: el inventario solo ejecuta `<binario> --version` si el ejecutable (enlaces resueltos) y cada
   carpeta hasta `/` son de root y nadie más puede escribirlos (`ExecutableTrustChecker`). Antes, un usuario sin
   privilegios con un `~/node` escuchando en un puerto conseguía que el agente (root) ejecutara su binario.
2. **Sin bajas falsas**: un error leyendo `/etc/os-release` o el kernel ya no se ignora; la pasada falla y se repite.
   Un fallo puntual de los sockets conserva el inventario anterior (antes, la pasada siguiente daba todo como
   `detected`).
3. **DDD**: los helpers de primitivos y `Tr` pasan a `shared/domain/services` (el dominio ya no importa ni
   `core/config` ni `shared/application`); el repositorio de inspect de Docker se funde en el de `docker`; enums para
   claves de la API de Docker, os-release, prefijo de lote (`SpoolEnum`) y formato de fecha compartido; entidades por
   `…FromPrimitives` con trim; sin argumento bandera en el detector de cambios; mensajes del agente en
   `AgentMessageEnum`; constantes de versión privadas (`appVersion`).

## 0.6.0 — 2026-11-27

Inventario de versiones de la infra del host (monitor `infra_versions` del panel, backend 0.13.0): es lo que va a
cruzar con CVE el módulo de alertas de seguridad.

1. **Módulo `infraversions`** con `CollectInfraVersions` (`infra-versions-collect --force=1`): si le toca
   (`interval_seconds`, 6 h por defecto) hace el inventario, lo compara con `state/infra-versions.json` y manda solo los
   cambios como `infra_component` (`detected`, `changed`, `removed`; la primera vez todo con `is_initial`), y cada 24 h el
   inventario entero (`present`) para que el backend rehaga su foto. Uno por agente; sin monitor borra el estado.
2. **Qué entra**, cada pieza marcada `is_exposed` si se ve desde fuera (escucha o publica un puerto en una IP que no es
   loopback):
   - **sistema**: distribución (`/etc/os-release`), kernel y motor de Docker (`GET /version`).
   - **Docker** (`is_docker_included`): contenedores en marcha por el socket (solo GET). Versión por las variables
     `*_VERSION` de las imágenes oficiales (`NGINX_VERSION`, `PHP_VERSION`, `MARIADB_VERSION`, `PG_VERSION`…), por la
     etiqueta de la imagen (`org.opencontainers.image.version` en traefik, `com.microsoft.version` en mssql) o por el
     tag. Red del host = expuesto, por prudencia.
   - **nativo** (`is_native_included`): programas del host que escuchan, de la foto de sockets del módulo
     `connections`. Fuera los de un contenedor (por su cgroup), `docker-proxy` y el propio agente. Solo los conocidos
     (`NativeProgramRuleEnum`: nginx, apache, traefik, php, python, mariadb/mysql, postgres, redis, sshd…) se lanzan
     con `--version`, sin shell y con 5 s como máximo; el resto sale con su nombre y sin versión.
3. Docker que no responde no da bajas: sus piezas se mantienen y se avisa en consola. Una versión que no se ha podido leer
   no pisa la conocida. Solo Linux: en Windows y macOS, aviso `is_unavailable` una vez.
4. Probado contra el backend local con los contenedores del equipo (mysql, postgres, redis, mongo, mssql, php…): 13
   piezas, 2 expuestas; un redis temporal en `0.0.0.0` sale `detected` y `removed` con gravedad info.

## 0.5.1 — 2026-11-18

1. **Repaso DDD del módulo `connections`** (sin cambio de comportamiento):
   - Entidades por `XxxFromPrimitives` como el resto del cliente (`SocketEntity`, `ProcessEntity`,
     `ConnectionChangeEntity`; `ConnectionEntityFromSocketAndProcess`), no `NewXxx`.
   - Sin literales sueltos: rutas y columnas de `/proc` y `/etc/passwd` en `ProcNetEnum` (`ProcNetColumnEnum`,
     `ProcPathEnum`, `PasswdColumnEnum`, `IpVersionEnum`); separador de claves, `*` y `firefox(4321)` en
     `ConnectionFormatEnum`; mensajes del evento en `ConnectionEventMessageEnum`.
   - `CollectConnectionChangesService` con el DTO y la foto como variables de instancia (`loadConnectionsState`,
     `tryToLoadConnectionEntities`), sin struct privado; dependencias en el orden shared → módulo (repos → servicios).
   - `UsersReaderPasswdRepository` ya no se traga el error de lectura (sin fichero sigue siendo un mapa vacío).
   - Orden de imports por grupos (shared → agentconfig → collectors → hostmetrics → connections → docker → shipper →
     agent) en lo tocado, incluidos `agent-run` y el registro de comandos.

## 0.5.0 — 2026-11-18

1. **Agente de red** (módulo `connections`, copiado de trafficker y adaptado): si el panel tiene un monitor
   `connections` para este agente (backend 0.11.0), cada `interval_seconds` toma la foto de los sockets
   (`/proc/net/{tcp,tcp6,udp,udp6}` + `/proc/<pid>/fd`, solo stdlib), aplica su config (loopback, procesos y puertos
   ignorados) y manda **solo los cambios** como `net_connection`: `opened` / `closed` (con `duration_seconds`) y
   `listen_opened` / `listen_closed`. La primera pasada manda lo que ya estaba abierto con `is_initial`. Foto anterior en
   `state/connections.json`; si el monitor desaparece del panel, deja de muestrear y borra ese fichero. Una conexión que
   se deja de vigilar por cambiar la config no cuenta como cierre.
2. **Solo Linux** (build tags): en Windows y macOS compila pero no muestrea y avisa una vez al backend con un evento
   `is_unavailable` (warning en el panel). Sin root, los sockets de otros usuarios salen con proceso `?` y `agent-run`
   lo avisa.
3. `connections-collect [--force=1]` (una pasada suelta; para listar conexiones en consola está trafficker),
   `config-check` enseña `connections_monitor` y el arranque de `agent-run` dice `connections on/off`. Un segundo monitor
   `connections` para el mismo agente se ignora con aviso.

## 0.4.2 — 2026-11-17

1. **Carpeta de instalación `gosiem-client`** (antes `siem-client`): `install.sh` instala en `/opt/gosiem-client` e
   `install.ps1` en `C:\programs\gosiem-client`. El binario sigue siendo `siem-client` y el servicio / la tarea
   programada no cambian de nombre. Un agente ya instalado no se mueve solo: si se relanza el instalador, queda una
   instalación nueva en la carpeta nueva y la vieja hay que desinstalarla a mano.

## 0.4.1 — 2026-11-16

1. **Seguridad — `install.ps1`**: la carpeta de instalación deja de heredar permisos de `C:\` (ahí "Usuarios
   autentificados" puede modificar): solo SYSTEM y Administradores (sin admin, el usuario actual) y dueño
   Administradores. Antes cualquier usuario del equipo podía cambiar el `.exe` o el `siem-client.json` que la tarea
   ejecuta como SYSTEM, o leer el token del `.env`. Relanzar el instalador corrige las instalaciones existentes.

## 0.4.0 — 2026-11-16

1. Cada envío (también el latido) lleva `agent.client_path`: la ruta absoluta del ejecutable (`os.Executable`, con los
   symlinks resueltos). El panel la usa para decir dónde desinstalar el agente cuando se borra su proyecto. Un backend
   anterior a 0.8.0 la ignora.

## 0.3.0 — 2026-11-15

1. **Config remota**: el agente baja del backend lo que tiene que vigilar (`GET .../agent-config`, los monitores que se
   crean en el panel) al arrancar y cada 60 s, y lo guarda en `state/remote-config.json` (si el backend no responde,
   sigue con la última). `APP_SIEM_REMOTE_CONFIG` (defecto 1). Comando `config-sync`.
2. `siem-client.json` pasa a ser **opcional**: con `.env` (endpoint + token) basta; si existe, se suma a lo remoto. Un
   agente sin nada que vigilar todavía arranca igual (latido) y espera a que lleguen monitores.
3. Monitores `folder` y `log_pattern` del panel como watchers (`start_at` end): `log_pattern` solo manda las líneas que
   casan con su regex `match` y puede forzar la `severity`; sus líneas llevan `attributes {monitor_uuid, monitor_type}`.
   Los watchers locales también admiten `match` y `severity`. Un monitor remoto que no vale se ignora con aviso.
4. Módulo `hostmetrics` (Linux): monitores `cpu` (`/proc/stat`), `memory` (`/proc/meminfo`), `disk` (statfs), `network`
   (`/proc/net/dev`, Mbit/s) y `gpu` (`nvidia-smi`) como eventos `host_metric` con `attributes.value`; una métrica no
   disponible se avisa una sola vez (`is_unavailable`). Comando `metrics-collect [--force=1]`.
5. `make dist` copia además los binarios a `backend/public/downloads/` (`siem-client-{linux,windows,macos}-<versión>`).

## 0.2.0 — 2026-11-15

1. Módulo `docker` (colector nativo, solo stdlib, por el socket `/var/run/docker.sock`): estados de los contenedores
   (estado de partida + cambios: para, arranca, reinicio, OOM, health, borrado), recursos (cpu/memoria/red cada
   `stats_interval_seconds`), logs de los contenedores (cursor por marca de tiempo, `logs_include`/`logs_exclude`, nunca
   el propio agente) y eventos del daemon (sin `exec_*`). Bloque `docker` en `siem-client.json`; comando `docker-collect`.
2. Eventos del daemon en ventanas contiguas con nanosegundos (con segundos enteros se perdía un `start`).
3. Compose local: socket de Docker montado en solo lectura.

## 0.1.1 — 2026-11-15

1. Prueba en local con una carpeta real de Windows: el compose monta `SIEM_WATCH_HOST_PATH` (docker/.env) en solo
   lectura en `/watch/host` y `siem-client.docker.json` la vigila (watcher `host-folder`, patrón `*`).
2. Dev Container `prj-go/.devcontainer/siem-client`: VS Code dentro del contenedor del agente (sin Go en Windows).

## 0.1.0 — 2026-11-15

1. Primera versión, esqueleto de consola de `yt-downloader`: módulos `agentconfig`, `collectors`, `shipper`, `agent`.
2. `siem-client.json`: carpetas vigiladas (glob, recursivo, `start_at`) y comandos programados (intervalo, timeout);
   endpoint y token en `.env`. `config-check` lo valida todo.
3. `agent-run`: lee las líneas nuevas (offset por fichero, detecta truncado), lanza los comandos a los que les toca y
   lo deja en un spool en disco; envía el spool al backend con reintento (backend caído = el spool espera) y latido.
4. Sin dependencias de terceros (solo la stdlib de Go): binarios para Linux, Windows y macOS.
