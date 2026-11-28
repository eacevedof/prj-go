# changelog — siem-backend

La versión es `appVersion` en `src/modules/shared/infrastructure/repositories/configuration/environment_reader_raw_repository.go`
(la muestra el dashboard). Lo más nuevo arriba.

## 0.20.75 — 2026-11-28

perf: las 6 facetas del visor de eventos en una sola consulta (de 8-9 s a 2-3 s sobre el bind-mount local) [to-do 10]

GetTopValuesOfFacetFields lee los eventos filtrados una vez (CTE MATERIALIZED) y agrupa cada faceta sobre esa copia, en vez de 6 GROUP BY sobre la tabla. Misma respuesta byte a byte (comparada sobre una copia de la BD local, 41.744 eventos en 24 h). El servicio ordena cada faceta por eventos y valor, como antes.

## 0.20.74 — 2026-11-28

docs: changelog y README citan appVersion, la constante privada desde 0.20.38

## 0.20.73 — 2026-11-28

refactor: GetHttpRequest pasa a GetHttpRequester y httpRequest a httpRequester en todos los controllers [id 11]

El getter de AbstractHttpController devuelve un *HttpRequester: el nombre del metodo y de las variables repite el tipo completo.

## 0.20.72 — 2026-11-28

refactor: tryToLoadProject en CreateAgentService y UpdateProjectService [id 6]

Mismo nombre CQS que en GetProjectDetailService: un loader que puede abortar el caso de uso.

## 0.20.71 — 2026-11-28

refactor: facetas e histograma de eventos toman la hora de DateTimer, no de time.Now [repaso: otros]

GetEventsFacetsService y GetEventsHistogramService pasan DateTimer.GetNowDtIntoTargetTz a HistogramBucketCalculator.GetRange, que ahora recibe nowDt y devuelve error si una fecha no se puede leer (antes se ignoraba).

## 0.20.70 — 2026-11-28

refactor: borrado IngestException BadRequestCustom sin uso [repaso: otros]

Ningun codigo de ingest lo llamaba.

## 0.20.69 — 2026-11-28

refactor: el test de umbrales de host_metric pasa al test del resolver de gravedad [repaso: tests]

TestHostMetricSeverityByMonitorThresholds estaba en events_filter_and_histogram_test.go; ahora en event_severity_resolver_test.go.

## 0.20.68 — 2026-11-28

refactor: que filtro aplica cada faceta pasa del repo a FilterFieldByFacetField [id 31]

EventsReaderSqliteRepository.GetFilterFieldByFacetField (regla en un repo, leida desde el servicio) -> mapa FilterFieldByFacetField en events_filter_field_enum.go que lee GetEventsFacetsService. Mismo resultado: agent_name -> agent_uuid, project_name -> project_uuid, el resto el propio campo.

## 0.20.67 — 2026-11-28

refactor: la regla de monitores repetidos y la de umbrales salen del trait a servicios de dominio [id 30]

Nuevo MonitorCollisionFinder (choque por recurso y ambito, con test); umbrales NULL en tipos sin valor numerico -> MonitorFieldsValidator.GetNormalizedThresholds. MonitorSaverTrait solo lee el repo y lanza la excepcion.

## 0.20.66 — 2026-11-28

refactor: sin logica en los DTO de monitors e ingest [id 29]

MonitorInput ya no elige el intervalo por defecto por tipo: guarda si llega interval_seconds y el valor lo decide MonitorFieldsValidator.GetDefaultIntervalSeconds via MonitorSaverTrait.GetIntervalSeconds, con el tipo real del monitor (al editar, el guardado: antes se usaba el monitor_type del body). Borrado ProcessIngestQueueResultDto.GetTotalBatches (sin uso).

## 0.20.65 — 2026-11-28

refactor: errores de serializacion y de JSON guardado que se tragaban pasan a propagarse [id 27]

MonitorEntity.GetConfigJson devuelve (texto, error) y lo propaga MonitorsWriterSqliteRepository; GetAgentConfigService.getConfigHash devuelve (hash, error); EventsReaderSqliteRepository.getAttributesOrNil propaga un attributes guardado que no es JSON (NULL o "" siguen siendo nil). En EventNormalizer los attributes que no se pueden serializar se descartan con el evento guardado: es la regla declarada del evento (un evento malo no tumba el lote), ahora en un solo sitio (getAttributesAndJsonOrEmpty) que ademas serializa una vez.

## 0.20.64 — 2026-11-28

refactor: literales y numeros sueltos de monitors, ingest, events y cves a sus enums [id 20]

MonitorUuidEnum.PREFIX (antes const en la entidad), MonitorResourceKeyEnum (separador, largo de raiz y separadores de ruta de MonitorResourceKeyer), EventDefaultEnum.EMPTY_COMMAND_OUTPUT (antes const en EventNormalizer), IngestFormatEnum (separador tipo|nombre de la source y [] del controller), CveSourceEnum.EPSS_CVE_SEPARATOR/HTTP_SCHEME/HTTPS_SCHEME. Sin tocar las regex/tablas del bloqueado 54.

## 0.20.63 — 2026-11-28

refactor: funciones de paquete con comportamiento de monitors y events pasan a metodos de instancia [id 19]

MonitorEntity.ToPrimitivesOrEmpty con receptor nil; GetFloatOrNil -> MonitorThresholdCaster (en entities: services importa entities y no puede ir alli); getMonitorInputPrimitives y getFilterPrimitives -> traits embebidos en sus controllers; getIntOrDefaultIfEmpty -> metodo de SearchEventsDto.

## 0.20.62 — 2026-11-28

refactor: los repos ya no recortan error_message ni last_message [id 16]

El recorte pasa a ProcessIngestQueueService.getTruncatedErrorMessage y a EventEntity.GetSourceLastMessage; IngestQueueWriterSqliteRepository y SourcesWriterSqliteRepository guardan lo que reciben.

## 0.20.61 — 2026-11-28

refactor: SQL de monitors, dashboard y sources con parametros desde enums y alias leidos por KeyEnum [id 15]

IN ('metric','file') e IN ('pending','failed') pasan a ? con SourceTypeEnum y QueueStatusEnum. Alias n_rows, project_id, last_event_at y source_id leidos con MonitorsKeyEnum/DashboardKeyEnum/EventsKeyEnum; GetDbSizeBytes ya no se llama n_rows sino db_size_bytes.

## 0.20.60 — 2026-11-28

refactor: nombres semanticos en CveComponentsSorter y CheckCvesService [id 11]

result -> worstSeverityComparison; rows/row -> productVersionRows/productVersionRow.

## 0.20.59 — 2026-11-28

refactor: separador de la clave de una pieza del inventario desde CvesKeySeparatorEnum [id 9]

Nuevo CvesKeySeparatorEnum.COMPONENT_KEY (origen|donde|producto) en vez del literal "|" de InfraComponentEntity.GetComponentKey; no se reutiliza PRODUCT_VERSION porque es otra clave aunque hoy tenga el mismo valor.

## 0.20.58 — 2026-11-28

refactor: orden de campos de instancia (shared, luego modulos por dependencia; Repository antes que Service) [id 8]

create/update_monitor_service (MonitorSaverTrait tras los compartidos), enqueue_ingest_batch_service (repo de agents antes que su servicio), get_dashboard_service (AgentStatusResolver junto a lo de agents). Constructores en el mismo orden.

## 0.20.57 — 2026-11-28

refactor: orden de imports en monitors_with_states_builder y project_health_resolver_test [id 7]

Enum antes que Entity en el grupo de monitors y el paquete tests en su propio grupo tras la stdlib, como el resto de tests.

## 0.20.56 — 2026-11-28

refactor: nombres CQS de los metodos que pueden abortar o que aplican umbrales [id 6]

loadProjectOrFail -> tryToLoadProject (GetProjectDetailService), GetAgentIdOrFail -> TryToGetAgentIdOrFail (MonitorSaverTrait y sus llamadas en create/update_monitor_service), loadMonitorThresholds -> applyMonitorThresholds (ProcessIngestQueueService).

## 0.20.55 — 2026-11-28

fix: los mensajes de tipo de evento o de source no valido se sacan de los enums de valores [id 72]

EventsMessageEnum lleva {0} y EventsSearchValidator lo rellena con EventSeverityEnum/EventTypeEnum/SourceTypeEnum.VALUES: faltaban net_connection, infra_component, network e inventory y no se volveran a quedar atras. Ficheros: events/domain/enums/events_message_enum.go, events/domain/services/events_search_validator.go; test en events_filter_and_histogram_test.go.

## 0.20.54 — 2026-11-28

fix: la pasada de CVE no vuelve a preguntar a endoflife.date por un slug que ya ha fallado [id 65]

CheckCvesService guarda en endOfLifeErrorsBySlug el fallo de cada slug durante la pasada: los demas productos+version del mismo slug se marcan con el mismo last_error sin otra espera de hasta 30 s. Fichero: cves/application/checkcves/check_cves_service.go.

## 0.20.53 — 2026-11-28

fix: un config de monitor guardado que no es un objeto JSON da error en vez de quedarse vacio [id 61]

MonitorEntityFromPrimitives devuelve (entidad, error): un texto que no decodifica como objeto JSON ya no se convierte en {} en silencio (el agente aplicaria los valores por defecto). NULL, "" y null siguen siendo config vacia. Lo propagan MonitorsReaderSqliteRepository y los servicios de alta y edicion. Ficheros: monitors/domain/entities/monitor_entity.go, monitors_reader_sqlite_repository.go, create/update_monitor_service.go; test nuevo tests/modules/monitors/domain/entities/monitor_entity_test.go.

## 0.20.52 — 2026-11-28

fix: el lote de la cola falla y se reintenta si no se pueden leer los monitores [id 56]

ProcessIngestQueueService.getMonitorEntitiesByUuid se tragaba el error de GetMonitorsByProjectId y el lote entraba sin umbrales (gravedades equivocadas). Ahora el error sube hasta moveBatchToEventsOrMarkAsFailed: el lote cuenta como fallido y sigue pending para la siguiente pasada. Fichero: ingest/application/processingestqueue/process_ingest_queue_service.go.

## 0.20.51 — 2026-11-28

refactor: literales de mailer, devops, downloads y agents a enums [id 20]

AlertEmailFormatEnum para remitente, asunto y cuerpo (cuerpo sustituido en una sola pasada) y mapas de AlertEmailTypeEnum por constante; start/end de migraciones en MigrationsMessageEnum; prefijo de ocultos en DownloadsConstantsEnum; is_enabled sin 0/1 a mano (GetBoolOrDefault en la entidad, bool enlazado en el UPDATE). Probado por API: alta, is_enabled false/true/0/"1" y renovar token.

## 0.20.50 — 2026-11-28

refactor: literales de los componentes y traits de shared a constantes y LogEnum [id 20]

LogTrait: tipos/niveles e ip desconocida en LogEnum, colores de LogDebugCli por CliColorTrait (misma salida). Constantes privadas del paquete en Logger (permisos, extensiones), FuncMailer (cabeceras MIME, 76, mime por defecto), DbFactory (driver, pragmas, conexiones), HttpRequester (zona Local, largo del idioma, separador), EnvironmentReaderRawRepository (on/yes) y AbstractConsoleCommand (--clave=, sangria).

## 0.20.49 — 2026-11-28

refactor: literales de cmd/ a constantes y enums [id 20]

IndexMain: cabeceras de seguridad en HttpEnum, tipos de log en el nuevo LogEnum y titulos/claves del log en constantes del fichero (CORS sin tocar: bloqueado 75). main.go: flag, direccion y timeout. PublicFilesServer: no-cache en HttpEnum, extensiones, cierre del head y enlace de precarga. ConsoleMain: alias por defecto, nombre y titulos del log. Probado: portada con precargas y cabeceras.

## 0.20.48 — 2026-11-28

refactor: Logger, FuncMailer y HttpRequester sin dependencias de otro codigo de la app [id 24]

Logger: formatos de fecha propios y sin caer a configuration (todos los que llaman pasan PATH_LOGS). FuncMailer: SetSendmailPath, lo fija SendAlertEmailService desde el entorno. HttpRequester: UserAgentParser pasa a su paquete (solo lo usaba el) y el cast a texto es propio en vez de sharedservices.ToString.

## 0.20.47 — 2026-11-28

refactor: componentes que se tragaban errores devuelven (valor, error) [id 25]

HttpRequester.LoadJsonBodyIntoPost devuelve error: IndexMain responde 413 si el body pasa de MaxBytesReader y 400 si no es un objeto JSON. ServerIdentifier, DateTimer.GetSecondsBetween, el adjunto de FuncMailer y GetJsonEncoded propagan; llamadas ajustadas en log_trait, send_alert_email_service, abstract_rest_controller, get_dashboard_service y enqueue_ingest_batch_rest_controller. Probado con curl: 400 y 413.

## 0.20.46 — 2026-11-28

refactor: la lectura de la carpeta de migraciones pasa a MigrationsFilesReaderDiskRepository [id 28]

RunMigrationsService hacia os.ReadDir (E/S en el servicio). El repo de disco lista los .sql por nombre; el servicio aparta el de la tabla de control. Probado: ./console run-migrations sobre una BD vacia.

## 0.20.45 — 2026-11-28

refactor: ToPrimitivesOrEmpty de proyecto y agente como metodo que acepta nil [id 19]

Era una funcion de paquete con comportamiento; ahora metodo con receptor puntero (nil = vacio). Llamadas actualizadas en los servicios de projects y agents. Ficheros: project_entity.go, agent_entity.go y sus servicios.

## 0.20.44 — 2026-11-28

refactor: errores que se ignoraban con _ se propagan [id 13]

LastInsertId y Rollback (errors.Join con el original) en AbstractSqliteRepository; Close en DbFactory.CloseAll (devuelve error); Encode en PrintResult (sale con 2); Setenv y lectura del .env en core/config (sin fichero sigue sin ser error); WalkDir en PublicFilesServer (si falla, portada sin precargas).

## 0.20.43 — 2026-11-28

refactor: projectFieldsErrors/agentFieldsErrors en vez de errors, primitives en el masker [id 11]

Nombres por el concepto: la pila de errores de campos de proyecto/agente (servicios y validadores) y el map que enmascara SensitiveDataMasker. Ficheros: create/update_project_service, project_fields_validator, create/update_agent_service, agent_fields_validator, core/boot/sensitive_data_masker.go.

## 0.20.42 — 2026-11-28

refactor: mensajes de error de la carga del .env en SharedMessageEnum [id 10]

core/config/global.go montaba el error de claves obligatorias con literales; ahora salen de SharedMessageEnum con {0}/{1} (mismo texto). Ficheros: global.go, shared_message_enum.go.

## 0.20.41 — 2026-11-28

refactor: EnvironmentReaderRawRepository (shared) antes que los repos del modulo [id 8]

Orden de campos de instancia: shared primero (componentes, repos shared), luego los del modulo. Ficheros: create_agent_service.go, renew_agent_token_service.go.

## 0.20.40 — 2026-11-28

refactor: orden de imports con src/core en su grupo, separado de shared [id 7]

howto §1: stdlib, framework (src/core, src/console), shared, modulos, cada grupo separado. Ficheros: cmd/api/index_main.go, public_files_server.go, cmd/console/console_main.go, core/config/global.go, abstract_console_command.go, abstract_rest_controller.go, traits/log_trait.go.

## 0.20.39 — 2026-11-28

refactor: nombres por lo que devuelven en IndexMain y en la carga del .env [id 6]

IndexMain.exec devuelve el HttpResponder -> getHttpResponder. En core/config los privados appboot* pasan a loadEnvFile, getEnvFileValue, failIfMissingRequiredEnvKeys y getMissingEnvKeys (solo renombrados: siguen siendo funciones de paquete, bloqueado 44). Ficheros: cmd/api/index_main.go, src/core/config/global.go.

## 0.20.38 — 2026-11-28

refactor: version de la app en constantes privadas appVersion/appVersionUpdate [id 1]

Solo las lee EnvironmentReaderRawRepository por sus getters: no hace falta exportarlas (vault ddd-structure App version). Mismo valor, sin subir version. Fichero: environment_reader_raw_repository.go.

## 0.20.37 — 2026-11-28

fix: renovar token devuelve el agente releido tras el UPDATE [id 62]

RenewAgentTokenService devolvia la entidad leida antes del UPDATE (updated_at viejo). Ahora la relee por id, como UpdateAgentService. Fichero: renew_agent_token_service.go.

## 0.20.36 — 2026-11-28

fix: el router compila los patrones de ruta una vez al arrancar [id 60]

GetRunData compilaba una regex por ruta en cada peticion. ApiRouterGetInstance las compila al crear el router e IndexMain guarda un solo router para todas las peticiones. Ficheros: src/core/boot/api_router.go, cmd/api/index_main.go.

## 0.20.35 — 2026-11-28

fix: la consola sale con 1 o 2 y avisa por stderr ante alias desconocido o panic [id 59]

ConsoleMain.Exec solo imprimia el error en debug y salia con 0. Ahora un alias que no existe sale con EXIT_CODE_DOMAIN_ERROR y su mensaje en stderr; un panic se loguea como antes, avisa en stderr y sale con EXIT_CODE_INFRASTRUCTURE_ERROR. Fichero: cmd/console/console_main.go.

## 0.20.34 — 2026-11-28

fix: is_enabled del agente acepta bool, numero y texto [id 55]

UpdateAgentDto leia is_enabled con ToInt: un "true" (texto) daba 0 y desactivaba el agente. GetBoolOrDefault en primitives.go acepta bool, numero y "true"/"false"/"1"/"0"; ausente o vacio sigue siendo activo. Test en tests/modules/agents/application/updateagent.

## 0.20.33 — 2026-11-28

refactor: Events, Cves y Dashboard usan TimeUnitEnum y NavigationView.getEventsHash [ids 20, 36]

HistogramScaler, TimeRangeResolver y CvesView dejan sus constantes de tiempo y leen Shared TimeUnitEnum. EventFilterFieldEnum toma project_uuid, agent_uuid y source_name de EventsHashKeyEnum, y el enlace a los eventos del detalle de proyecto se monta con NavigationView.getEventsHash.

## 0.20.32 — 2026-11-28

refactor: UNEXPECTED_ERROR de Monitors, Cves, Events y Dashboard desde SharedMessageEnum [id 23]

Se quita la copia de UNEXPECTED_ERROR de MonitorsMessageEnum, CvesMessageEnum, EventsMessageEnum y DashboardMessageEnum: sus controllers leen SharedMessageEnum.UNEXPECTED_ERROR, como el resto de modulos.

## 0.20.31 — 2026-11-28

refactor: rutas de la API de Monitors, Cves, Events y Dashboard desde Shared ApiPathEnum [id 23]

Los repos HTTP de los cuatro modulos dejan sus constantes PATH_* y leen ApiPathEnum, como ya hacian Projects, Agents, Session y Downloads. El alta de monitor usa el mismo segmento monitors que el lector.

## 0.20.30 — 2026-11-28

refactor: el arranque y el menu usan las vistas partidas de Monitors y Events [id 35]

main.js arranca MonitorsTableView, MonitorFormDialogView y las cuatro vistas de Events; LoadMenuController y RunMenuActionController hablan con MonitorFormDialogView. Se borran las fachadas MonitorsView y EventsView.

## 0.20.29 — 2026-11-28

refactor: EventsView se parte en EventsFiltersView, EventsHistogramView, EventsFacetsView y EventsTableView [id 35]

EventsFiltersView es la duena del estado del hash (getState/goToState) y atiende los + / − de toda la seccion; histograma, facetas y tabla pintan lo suyo y lo leen de ella. SearchEventsController usa las cuatro (los nombres de eventos y facetas los aprende EventsFiltersView); los 4 casos de uso siguen igual. Mismos ids del DOM: DOM y hashes identicos al de antes en una prueba con DOM falso. EventsView queda como fachada transitoria para main.js.

## 0.20.28 — 2026-11-28

refactor: MonitorsView se parte en MonitorsTableView y MonitorFormDialogView [id 35]

Tabla y filtros por un lado; modal de alta y edicion por otro (patron ProjectsTableView + ProjectFormView): Editar pasa por MonitorsEventEnum.EDIT_MONITOR_REQUESTED, que atiende UpdateMonitorController. Mismos ids del DOM y mismo comportamiento; los controllers de Monitors usan las dos vistas. MonitorsView queda como fachada transitoria para main.js y Menu (LoadMenuController, RunMenuActionController).

## 0.20.27 — 2026-11-28

refactor: EventsFiltersDto pasa a AbstractEventsFiltersDto [id 23]

La base comun de SearchEventsDto, GetEventsHistogramDto y GetEventsFacetsDto no es un caso de uso: lleva el prefijo Abstract como AbstractMonitorFieldsDto (Events/Application/AbstractEventsFiltersDto.js).

## 0.20.26 — 2026-11-28

refactor: alta y cambio de monitor comparten AbstractMonitorFieldsDto y MonitorPayloadResolver [id 23]

#getMonitor/#getApiMonitor, duplicados en CreateMonitorService y UpdateMonitorService, pasan al servicio de dominio MonitorPayloadResolver; UpdateMonitorDto ya no hereda de CreateMonitorDto: los dos extienden AbstractMonitorFieldsDto (campos del formulario, getWrittenMonitor como EventsFiltersDto.getFilters) y cada uno anade su uuid.

## 0.20.25 — 2026-11-28

refactor: metodos con argumento flag partidos por intencion en Events y Monitors [id 22]

EventsQueryParser.getStateWithFilter(isExcluded) -> getStateWithIncludedFilter/getStateWithExcludedFilter; EventsView.renderLoading(isLoading) -> renderLoading/renderLoaded (+ SearchEventsController) y #getPagerLinkHtml(isEnabled) -> #getPagerLinkHtml/#getDisabledPagerLinkHtml; tech-debt 25 en MonitorsView: renderBusy(isBusy) -> renderBusy/renderIdle (+ CreateMonitorController, UpdateMonitorController).

## 0.20.24 — 2026-11-28

refactor: numeros y cadenas magicos de Monitors, Cves y Events a enums y constantes de cabecera [id 20]

MonitorValidator lee los limites de MonitorFieldsEnum (como AgentFieldsEnum); el PERCENT de CvesView y CveDetailView pasa a CvesFormatEnum; CvesFilterer usa CveSeverityEnum.NO_MINIMUM_RANK en vez de -1; EventsView (ejes del histograma y barra de faceta) y la pastilla de Estado de MonitorsView, a const de cabecera (howto §2.5). SECONDS_PER_DAY queda para la integracion.

## 0.20.23 — 2026-11-28

refactor: trim de las cadenas al construir los result DTO [id 12]

DeleteMonitorResultDto (monitorUuid), GetEventsHistogramResultDto (from, to) y GetProjectDetailResultDto (serverNow) recortan como el resto de DTO (ddd-structure §DTO).

## 0.20.22 — 2026-11-28

refactor: nombres genericos por el concepto que llevan en Monitors, Cves y Events [id 11]

MonitorsView (primitives -> monitorFormPrimitives), CvesView (checkTextParts, noCvesText, cveMetaText), EventsView (bucketInfo, facetValues/facetValue), SearchEventsController (eventsFiltersPrimitives, settledResult) y MonitorConfigResolver (writtenInterval, writtenThreshold).

## 0.20.21 — 2026-11-28

refactor: orden de imports de SearchEventsController [id 7]

Dentro de la capa de aplicacion de Events, primero los Dto y luego los Service (ddd-clean-code §Import Order), en vez de parejas Dto/Service intercaladas.

## 0.20.20 — 2026-11-28

refactor: literales que repetian una clave ya declarada pasan a su KeyEnum [id 9]

Monitors: CreateMonitorResultDto/UpdateMonitorResultDto y ListMonitorsService con MonitorsKeyEnum; ProjectDetailView arma el enlace a eventos con EventFilterFieldEnum.PROJECT_UUID; EventsKeyEnum gana BUCKET_AT y TOTAL (HistogramScaler) y las facetas de EVENT_FACETS leen EventsKeyEnum.

## 0.20.19 — 2026-11-28

fix: intervalo de la comprobacion de CVE en minutos si es de menos de una hora [id 74]

CvesView redondeaba siempre a horas y con menos de 30 min mostraba "cada 0 h"; ahora #getNextCheckText usa CvesTextEnum.NEXT_CHECK_AT_MINUTES por debajo de una hora (minutos hacia arriba, nunca 0).

## 0.20.18 — 2026-11-28

fix: #/monitors, #/cves y la ficha de CVE emiten SCREEN_RENDERED [id 63]

ListAllMonitorsController, ListCvesController y GetCveController cierran el pintado con SharedEventEnum.SCREEN_RENDERED {isAutoRefreshed: true}, tambien tras un error, como GetDashboardController: sin el evento no habia auto-refresco ni pie de refresco. La parte de Agents queda para su agente.

## 0.20.17 — 2026-11-28

refactor: filtro de texto de la pantalla Agentes con debounce de 300 ms [otros: AgentsListView]

AgentsListView refiltraba a cada tecla; ahora espera 300 ms como AgentsTableView (enviar el formulario o limpiar
filtros aplican al momento y cancelan el pendiente).

## 0.20.16 — 2026-11-28

refactor: enlaces al visor de eventos con NavigationView.getEventsHash [id 36]

Nuevo Shared/Domain/Enums/EventsHashKeyEnum (project_uuid, agent_uuid, source_name) y NavigationView.getEventsHash
({projectUuid, agentUuid, sourceName}); AgentsTableView deja de montar a mano #/events?project_uuid=...&source_name=.
Events (EventFilterFieldEnum, ProjectDetailView) puede referenciarlo al integrarse.

## 0.20.15 — 2026-11-28

refactor: HttpRequester decide por Content-Type, sin tragarse el JSON roto [id 25]

response.json().catch(() => null) se tragaba cualquier fallo de parseo. Ahora una respuesta sin Content-Type JSON (la
pagina de error de un proxy, un 502) se normaliza como antes, y un JSON roto con Content-Type JSON propaga al
controller, que es quien captura (norma de componentes).

## 0.20.14 — 2026-11-28

refactor: LABELS de estados y sistemas a sus TextEnum [id 23]

ProjectHealthEnum, AgentStatusEnum y DownloadsOsEnum quedan solo con valores; lo que ve una persona pasa a
ProjectsTextEnum.HEALTH_LABELS, AgentsTextEnum.STATUS_LABELS y DownloadsTextEnum.OS_LABELS (ProjectsTableView,
AgentsListView, AgentsTableView y DownloadsView los leen de ahi).

## 0.20.13 — 2026-11-28

refactor: lo que deja el instalador del cliente en Projects ClientInstallEnum [id 23]

Nuevo Projects/Domain/Enums/ClientInstallEnum (servicio, carpetas por sistema, carpetas del instalador y rutas por
defecto), sacado de ClientOsEnum (queda solo con los host_os). Lo leen ClientUninstallCommandBuilder, ProjectDeletedView
y, desde Downloads, InstallInstructionsBuilder y DownloadsTextEnum, que repetian carpetas y nombre del servicio.

## 0.20.12 — 2026-11-28

refactor: UNEXPECTED_ERROR en SharedMessageEnum [id 23]

Nuevo Shared/Domain/Enums/SharedMessageEnum; los controllers de Session, Projects, Agents y Downloads lo usan y sus
MessageEnum pierden la copia (DownloadsMessageEnum queda vacio y sin uso: borrado). Dashboard, Monitors, Cves y
Events quedan para quien los integre.

## 0.20.11 — 2026-11-28

refactor: rutas de la API en Shared ApiPathEnum [id 23]

Nuevo Shared/Domain/Enums/ApiPathEnum con todas las rutas /api/v1/...; lo usan los repos HTTP de Session, Projects,
Agents y Downloads, y AgentsIngestEnum. Los de Dashboard, Monitors, Cves y Events quedan para quien los integre.

## 0.20.10 — 2026-11-28

refactor: sin argumentos flag en vistas de Shared, Projects y Agents [id 22]

NavigationView renderRefreshInfo(isAutoRefreshed, ...) -> renderAutoRefreshInfo / renderRefreshOffInfo;
LayoutView renderSidenavCollapsed(bool) -> renderSidenavCollapsed / renderSidenavExpanded; AgentFormView y
ProjectFormView renderBusy(isBusy) -> renderBusy / renderIdle (tech-debt 25). Los controllers eligen el metodo.

## 0.20.9 — 2026-11-28

refactor: equivalencias de tiempo compartidas en TimeUnitEnum [id 20]

Nuevo Shared/Domain/Enums/TimeUnitEnum (SECONDS_PER_DAY y el resto de equivalencias que repetian varios ficheros);
lo usan DateTimer y RefreshScreenController. HistogramScaler, CvesView y TimeRangeResolver quedan para quien integra
Events y Cves.

## 0.20.8 — 2026-11-28

refactor: result DTO con trim y solo camelCase [ids 12, 18]

Los result DTO de Session, Projects, Agents y Downloads recortan sus textos al construirse. DeleteProjectService
mapea los agentes de la API con ProjectsKeyEnum (como GetProjectInstalledClientsService) y DeleteProjectResultDto
solo lee camelCase.

## 0.20.7 — 2026-11-28

refactor: nombres semanticos en DownloadsView [id 11]

projects/item -> agentsByProjectName, osDownload, installerFile, installerStep y macosProblem segun lo que recorren.

## 0.20.6 — 2026-11-28

refactor: claves de la API y estados con sus constantes [id 9]

CreateAgentService y UpdateAgentService montan el cuerpo y leen la respuesta con AgentsKeyEnum;
FilterAgentsController lee el uuid del proyecto con DashboardKeyEnum.PROJECT_UUID; ProjectHealthEnum.VALUES y LABELS
se construyen con las constantes (patron AgentStatusEnum).

## 0.20.5 — 2026-11-28

refactor: nombres CQS del proyecto en curso y de las opciones de estado [id 6]

SessionStorer y MenuView getCurrentProject/saveCurrentProject -> getCurrentProjectUuid/saveCurrentProjectUuid (lo que
guardan es el uuid); LoadMenuController #getStoredCurrentProjectUuid/#storeCurrentProjectUuid; AgentsTableView
#loadStatusOptions -> #renderStatusOptions (pinta el select, no carga un campo).

## 0.20.4 — 2026-11-28

fix: el filtro de proyectos compara sin tildes ni mayusculas [id 73]

ProjectsFilterer usa SearchTextNormalizer como AgentsFilterer y MonitorsFilterer: "produccion" encuentra
"Producción" en la tabla de proyectos.

## 0.20.3 — 2026-11-28

fix: una sesion corrupta en sessionStorage cuenta como ausente [id 64]

SessionStorer.getSession hacia JSON.parse sin proteger y el arranque se quedaba en blanco. Lo captura main.js (el
punto de entrada, unico que ya captura): borra la sesion y muestra la entrada. SessionStorer sigue sin capturar
(norma de componentes); tras borrarla, el resto de controllers leen una sesion valida o ninguna.

## 0.20.2 — 2026-11-28

fix: la pantalla Agentes emite SCREEN_RENDERED [id 63]

ListAllAgentsController cierra cada pasada (tambien tras un error) con SCREEN_RENDERED con auto-refresco, como
GetDashboardController: sin el, #/agents no se repintaba sola, el pie quedaba desfasado y el ?do= no se ejecutaba.
Solo lo emite ListAll: FilterAll pinta dentro de su dispatch (sincrono) y emitirlo al filtrar reiniciaria el reloj.

## 0.20.1 — 2026-11-27

Vulnerabilidades: las referencias de una CVE solo enlazan URLs `http`/`https` con host (refuerzo del `/security-review`).

1. `OsvVulnerabilityParser.getReferences` descarta al guardar las de otro esquema (`javascript:`, `ftp:`…).
2. `CveDetailView` solo pone en el `href` las `http(s)`; lo que ya estuviera en BD se muestra como texto.

## 0.20.0 — 2026-11-27

Descargas, paso 1, pestaña "Ya existe": botón **Renovar token y usarlo** para el agente elegido (servidor nuevo, sin
`.env`).

1. Confirmación en línea, como en la tabla de agentes: el token anterior deja de valer y el agente que lo use deja de
   enviar hasta poner el nuevo en su `.env`.
2. El token nuevo entra en los comandos del paso 2 y se enseña esa única vez con su Copiar; vale mientras ese agente
   siga elegido. Un token pegado sigue mandando.
3. `RenewInstallAgentTokenController` (Downloads) reutiliza `RenewAgentTokenService`; si falla, se quita la
   confirmación y sale el error.

## 0.19.0 — 2026-11-27

Descargas, paso 1: la pestaña "Ya tengo su token" pasa a "Ya existe" y admite las dos opciones.

1. **Elegir agente**: desplegable con todos los agentes de todos los proyectos (agrupados por proyecto, con su host).
   Como la API no da el token (en BD solo queda su sha256), los comandos van sin token y el instalador conserva el del
   `.env` del servidor al relanzarlo; el aviso dice el host y la ruta del agente y que en un servidor nuevo hay que
   pegar su token o renovarlo.
2. **Pegar su token**: como antes; si hay token pegado, manda sobre el agente elegido.
3. `ListInstallAgentsController` (Downloads) reutiliza `ListAllAgentsService`; se pide al entrar en Descargas y tras un
   alta hecha desde el asistente.

## 0.18.1 — 2026-11-27

Segundo repaso `/c-ddd` de la rama (backend y panel).

1. **CVE**: `/api/v1/cves/cve-2024-1` encuentra la CVE igual que en mayúsculas; si OSV o endoflife fallan para un
   producto, su `checked_at` no avanza (sigue la fecha de la última pasada buena, `last_error` dice el motivo); una
   vulnerabilidad que no se guarda es error (antes se perdía su match sin aviso). El 404 de endoflife.date es un dato,
   no un error del repositorio.
2. **Panel**: «Crear agente» desde cualquier pantalla trae siempre el proyecto del menú; las ayudas «?» se recolocan al
   hacer scroll; una CVE sin enlace de origen ya no pinta un enlace vacío.
3. **DDD backend**: la URL de ingesta sale de `EnvironmentReaderRawRepository.GetIngestEndpointUrl()` (ruta en
   `ApiRouteEnum`) y viaja en el ResultDto de alta y renovación de token (misma clave `endpoint_url`); `JsonEncoder` a
   `shared/infrastructure/components`; pesos de CVSS en `CvssWeightEnum`, formato de versión en `VersionFormatEnum`,
   fechas en `DateTimeFormatEnum`; los structs de valor de `cves` pasan a `…Primitives` (siem-howto §2.12); orden de
   imports; código muerto fuera.
4. **DDD panel**: alta de agente para Descargas con su propio evento (`CREATE_AGENT_FOR_INSTALL_REQUESTED`, sin
   bandera); `.env` y ruta de ingesta en `AgentEnvFileBuilder` / `AgentsIngestEnum`; config del monitor en
   `MonitorConfigResolver` (el DTO solo guarda primitivos); filtro del selector de proyectos en
   `ProjectOptionsFilterer`; textos de las vistas nuevas a sus `*TextEnum`; claves de la API por `MonitorsKeyEnum`;
   `LocaleEnum`, `SharedTextEnum`; un solo icono de copiar.

## 0.18.0 — 2026-11-27

1. **Renovar el token de un agente**: `POST /api/v1/agents/:agent_uuid/token` (`RenewAgentToken`) y botón «Renovar
   token» en su fila, con confirmación en la fila. El token nuevo se ve una vez, en el mismo bloque que tras el alta (con
   el `.env` montado); el anterior deja de valer en el acto. No se puede recuperar: en BD solo queda su sha256.
2. **Todo alta y edición en modal, en la pantalla en la que se está**: «Crear proyecto / agente / monitor» (menú lateral,
   desplegable «Crear» y botones de las pantallas Agentes y Monitores) abren su modal ahí mismo, sin saltar a
   Proyectos; agente y monitor traen elegido el proyecto del menú. Crear un monitor desde Monitores se queda en Monitores
   con la fila nueva. «Crear agente» de Descargas abre el mismo modal de agente (el formulario en línea desaparece) y el
   token vuelve al asistente sin salir de Descargas. En Descargas, «Crear uno nuevo / Ya tengo su token» y el sistema
   (Linux, macOS, Windows) son pestañas: hover en verde y la elegida con fondo verde, unida a la línea base.
3. **Ayudas «?» en el monitor de conexiones** (`HelpTipView`, al pasar el ratón o con el teclado; flotan sobre el modal
   sin que las corte su scroll): «Incluir loopback» explica qué es y cuándo vigilarlo (servicios locales, túneles,
   incidentes); «Puertos a ignorar» lista los puertos más usados con su servicio y avisa de no ignorar 22, 3389 ni 2375.
4. **Vulnerabilidades**: por fila solo la primera CVE; el resto, tras el botón «… y N más», que sigue desplegado tras el
   auto-refresco.
5. **Campos obligatorios con `*`** en todos los formularios de creación y edición: proyecto (nombre), agente (proyecto,
   nombre, latido), monitor (proyecto, tipo, nombre, intervalo, ruta, expresión regular) y alta de agente (también el que abre Descargas).
6. **Modal de monitor para todos los agentes**: «Proyecto» pasa a ser el primer campo.
7. **Pantalla Agentes**: la cabecera explica qué es un agente (el ejecutable del host que envía los eventos a GoSiem).
8. **Título y última miga** enlazan a la propia pantalla para refrescarla.
9. **Repaso `/c-ddd` de la rama** (backend y front):
   1. `.env.example` vuelve a traer `APP_DASHBOARD_TOKEN` vacío (traía `1234`).
   2. El resumen de la pasada de CVE cuenta los KEV desde la BD: si la descarga de KEV falla ya no dice 0.
   3. Persistencia: el reader de CVE decodifica y devuelve entidades (sin `_ = json.Unmarshal` en los servicios); la
      codificación a JSON de columna va en los writers y propaga el error; un `attributes` ilegible en la cola se
      reintenta en vez de perderse.
   4. Dominio: helpers de primitivos a `shared/domain/services`; contratos de OSV, EPSS y CVE a `cves/domain/entities`;
      enums para las claves de OSV, EPSS, KEV, endoflife.date y CVSS, el prefijo `CVE-` y las bandas de gravedad;
      `UpsertVulnerability` con `RETURNING id` y `UpdateKev` sin leer.
   5. Front: un controller por caso de uso (filtrar agentes, monitores y CVE va aparte); claves de la API y textos en
      sus enums; intervalo por defecto según tipo en `MonitorIntervalResolver`; gravedad de CVE en
      `CveSeverityResolver`; el buscador de agentes ignora tildes; el modal de borrar proyecto ya no habla en pasado.

## 0.17.2 — 2026-11-27

1. **Iconos del menú Crear**: Agente y Monitor llevan los mismos iconos que en el menú lateral (servidor y ojo), no el «+».

## 0.17.1 — 2026-11-27

1. **«Crear», no «Nuevo»**: botones, títulos de los modales y textos de lista vacía de proyectos, agentes y monitores
   dicen «Crear proyecto», «Crear agente» y «Crear monitor», como el menú (petición de Eduardo).

## 0.17.0 — 2026-11-27

**Vulnerabilidades (CVE)**: qué versiones de la infra tienen CVE conocidas y a cuál hay que actualizar.

1. **Inventario actual** (`app_infra_components`): lo mantiene el worker de la cola con los eventos `infra_component`
   del agente, en la misma transacción del lote. `detected`, `changed` y `present` hacen upsert y `removed` borra.
   Se borra en cascada con su agente o proyecto. Lo que no se confirma en 72 h se purga, porque el agente reenvía todo
   cada 24 h.
2. **Cron cada 4 h** (`APP_CVE_CHECK_INTERVAL_SECONDS=14400`; `0` lo apaga; la primera pasada, 30 s después de
   arrancar), más el comando `./console cve-check` para forzarlo:
   - Para cada par producto y versión distinto del inventario consulta **OSV** (ecosistema Bitnami, como
     `cve_check.py` del vault), con el detalle cacheado por `modified`.
   - Lo completa con **EPSS**, el catálogo **KEV de CISA** y **endoflife.date**.
   - A las fuentes solo viajan producto y versión, con el User-Agent `gosiem/<versión>`. Un fallo de red se guarda en
     `last_error` y la pasada sigue.
   - Tablas nuevas: `app_cve_checks`, `app_cve_vulnerabilities` y `app_cve_component_matches`. Van en una migración
     nueva: no hay que recrear la BD.
3. **API**:
   - `GET /api/v1/cves` devuelve el inventario por agente y pieza con sus CVE, ordenado de peor a mejor, con la última
     y la siguiente comprobación.
   - `GET /api/v1/cves/:cve_id` (CVE-… o id OSV) devuelve la ficha y las piezas afectadas; 404 si no existe.
4. **Pantalla Vulnerabilidades** (`#/cves`, menú Gestión, módulo de front `Cves`):
   - Una fila por pieza: agente (host), aplicación (expuesta o interna), versión (y si no tiene soporte) y sus CVE.
   - De cada CVE: enlace a la fuente original (NVD; OSV si no tiene id CVE), gravedad, EPSS, si se explota (KEV), en qué
     versión se arregla y su ficha.
   - Cabecera con la comprobación y un resumen.
   - Filtros de texto, gravedad mínima, solo con CVE y solo lo expuesto (`FilterCves` + `CvesFilterer`).
5. **Ficha** (`#/cves/<id>`): gravedad, CVSS, EPSS y percentil, KEV, fechas, alias, descripción, piezas afectadas de
   la infra con la versión que lo arregla, tramos de versiones afectadas y referencias.
6. **Limitaciones**:
   - Las entradas de Bitnami no traen vector CVSS, así que la nota sale vacía y la gravedad es la textual de OSV.
   - La distribución, el kernel, Docker, mssql y openssh no tienen paquete Bitnami y salen como «sin fuente de CVE».
   - Un paquete de distribución puede estar parcheado sin cambiar de versión, como avisa la Documentación.
7. Documentación › 5 - vulnerabilidades (CVE), y check de navegador nuevo, `cves` (14 pasos).

## 0.16.0 — 2026-11-27

Pantallas Agentes y Monitores con todos los de todos los proyectos.

1. **Menú**: «Agentes (binary)» y «Monitores» llevan a `#/agents` y `#/monitors`, no al detalle de un proyecto.
   Salen las acciones de menú `agents` y `monitors` y los `reveal()` que las servían.
2. **Agentes** (`AgentsListView` + `ListAllAgentsController`, caso de uso `ListAllAgents`): nombre y uuid, proyecto
   (enlace a su detalle), estado, host, cliente, último latido y errores y críticos de 24 h. Se filtra por texto y estado
   con el `FilterAgents` de siempre; el texto busca también el nombre del proyecto.
3. **Monitores** (`MonitorsListView` + `ListAllMonitorsController`, caso de uso `ListAllMonitors`): nombre y uuid,
   proyecto, ámbito, tipo, activo y cada cuánto. Se filtra por texto, tipo y activo con `FilterMonitors`.
4. Las dos pantallas son de solo lectura: editar, borrar y crear sigue en el detalle del proyecto, y «Ver en su proyecto»
   lleva ahí.
5. **API**:
   - `GET /api/v1/agents` (`dashboard/getallagents`) devuelve `{server_now, agents[]}`, con `project_uuid` y
     `project_name` y sin `sources`. La fila la monta `AgentSummaryBuilder`, compartido con el detalle de un
     proyecto.
   - `GET /api/v1/monitors` (`monitors/getallmonitors`) devuelve los monitores con su último valor
     (`MonitorsWithStatesBuilder`, compartido con `getprojectmonitors`) y `project_name`.
   - Orden: proyecto y luego nombre.
6. Check de navegador nuevo, `lists` (11 pasos). El paso 3 de `menu` mira ahora el enlace «Crear agente».

## 0.15.0 — 2026-11-27

Altas en modal, como la de monitores.

1. **Nuevo proyecto** y **Nuevo agente**: dejan de ser formularios plegables y se abren en un modal (`<dialog>`), tanto
   para el alta como para «Editar». Los abren el botón «Nuevo …» de su tarjeta, «Crear proyecto» o «Crear agente» del
   menú y «Editar» de la tabla. Los controllers no cambian: las vistas mantienen su API (`openCreate`, `renderProject`,
   `renderAgent`, `reset`).
2. **Todo modal lleva su × de cierre** en la cabecera (`.dialog-head` + `.dialog-close`): proyecto, agente, monitor y
   borrar proyecto. Cerrar con ×, con Cancelar o con Esc deja el formulario vacío y en alta.
3. El token de un agente recién creado se sigue enseñando una sola vez en el detalle del proyecto, debajo de la tabla.
4. Fuera el CSS de `.form-panel`. Checks `projects`, `agents`, `menu` y `elsewhere` adaptados al modal.

## 0.14.1 — 2026-11-27

1. Descargas: el botón «Descargar siem-client-…» va en verde con el texto en blanco (`button-primary`).
2. Todos los botones «Copiar» llevan el icono de portapapeles (`IconEnum.COPY`, `i-copy` en el sprite). El texto va en
   su propio `span`, así que al pulsar `CopyView` cambia solo la etiqueta («Copiado») y el icono se queda.
3. Descargas › 1 - agente: el texto explica qué es el agente (el binario que envía las métricas de la monitorización
   configurada en el panel) y que necesita un `.env` con la dirección del panel y el token generado. Debajo va un
   ejemplo de `.env` (`APP_SIEM_ENDPOINT_URL`, `APP_SIEM_API_TOKEN`).

## 0.14.0 — 2026-11-27

Visor de eventos: columnas a elegir, como en Discover, y repaso visual.

1. **Columnas del listado elegidas por ti**:
   - En el desplegable de un evento, cada campo (también los `attributes.*`) tiene un botón ▥ para añadirlo o quitarlo
     como columna.
   - Las elegidas sustituyen a Gravedad / Proyecto / Fuente / Mensaje (la fecha se queda). Cada cabecera lleva ‹ › para
     moverla y × para quitarla; ↺ vuelve a las de siempre.
   - Viajan en el hash (`columns=source_name,attributes.version`), así que la vista se puede guardar y compartir.
   - Lo calcula el servicio de dominio `EventFieldsReader`, el mismo que lista los campos del desplegable.
2. **Desplegable de un evento** en el tono suave de las facetas, pero en amarillo (`--warning-soft`), con las claves en
   negrita. Los tooltips de + / − dicen «Añadir como filtro: solo este valor» y «Añadir como filtro: todo menos este
   valor».
3. Las tarjetas del servidor ya no se levantan al pasar el ratón: no se pueden pulsar.
4. Menú: «Agentes» pasa a «Agentes (binary)».
5. Check de navegador nuevo, `columns` (16 pasos). También pasan `menu` y `events`.

## 0.13.0 — 2026-11-27

Monitor `infra_versions` (inventario de versiones de la infra del host) y evento `infra_component`: es el dato que
necesita el futuro módulo de alertas de seguridad para cruzar versiones con CVE.

1. **Monitor `infra_versions`** (uno por agente, como `connections`; ámbito un agente o todos, repetido → 409):
   `is_docker_included` (contenedores: versión por las variables `*_VERSION` de las imágenes oficiales, la etiqueta OCI
   o el tag) e `is_native_included` (servicios fuera de Docker que escuchan un puerto: `--version` del ejecutable), los
   dos activos por defecto. Intervalo por defecto 6 h (21600 s), mínimo 5 min (300 s), sin umbrales.
2. **Evento `infra_component`** → source `inventory` (`source_name` = el producto: nginx, php, redis…). Attributes en
   `InfraComponentAttributeEnum`: `action` (`detected`, `changed`, `removed`, `present`), `is_initial`, `origin`
   (`docker`, `native`, `system`), `product`, `version`, `previous_version`, `name`, `image`, `exe`, `is_exposed`,
   `previous_is_exposed`, `ports`, `version_source`, `is_unavailable`.
3. **Gravedad** (`EventSeverityResolver`): no se puede inventariar → warning; algo expuesto (ahora o antes) que aparece,
   cambia o desaparece → info; lo interno y el recordatorio `present` → debug.
4. CHECK de `monitor_type`, `event_type` y `source_type` editados en las migraciones originales: **hay que recrear la BD
   local** (como en 0.11.0). Modal de monitores con los dos checks, y fila nueva en Documentación › tipos de monitor.

## 0.12.11 — 2026-11-26

Repaso DDD del front (`/c-ddd` frente a `main`): sin cambios visibles, salvo que el buscador de monitores ahora busca
en los valores de su configuración (ruta, patrón, interfaz) en vez de en el texto de la columna.

1. **Filtro de monitores como caso de uso**: `FilterMonitors` (Dto, ResultDto, Service) + `MonitorsFilterer` de
   dominio + `FilterMonitorsController` (eventos `MONITORS_LISTED` y `MONITORS_FILTERS_CHANGED`), igual que agentes y
   proyectos; `MonitorsView` ya no filtra.
2. **Orden A→Z de proyectos en un caso de uso**: `GetProjectOptions` + `ProjectOptionsSorter` (Projects), usado por el
   menú, las altas de agente y de monitor y Descargas (antes, el mismo `sort` en tres sitios).
3. **Clientes instalados del modal de borrar**: caso de uso propio `GetProjectInstalledClients` (con
   `ProjectsReaderHttpRepository`) que devuelve ya la ruta resuelta; ni reutiliza `DeleteProjectResultDto` ni la vista
   llama a `ClientUninstallCommandBuilder`.
4. **Preferencias del armazón**: componente `PreferencesStorer` (localStorage, sin capturar) y
   `LoadLayoutPreferencesController` / `SaveLayoutPreferencesController`; `LayoutView` ya no toca el almacenamiento.
5. **Hashes solo en `NavigationView`**: `getProjectDetailHash` y `removeQueryParam` (los usan menú, tabla de proyectos y
   acciones del menú).
6. **Rápidos**: `IconEnum` compartido (sin ids de icono en línea), `SearchTextNormalizer` de dominio (sin
   `#getComparable` duplicado), `openCreateDialogInAgent` / `openCreateDialogForAllAgents` en vez de
   `openCreateDialog("", "")`, orden de imports en `LoadMenuController`, sin alias locales en `DashboardView`.

## 0.12.10 — 2026-11-26

1. **Agentes: host y ruta en la fila**: bajo el nombre, «host **nombre** · sistema · IP · visto hace…» y en otra línea
   «instalado en <ruta>» (el `client_path` que envía el siem-client desde la 0.4.0; si no, «ruta sin informar»).
   También en el detalle desplegable («Instalado en») y en el buscador de agentes.

## 0.12.9 — 2026-11-26

1. **Modal de borrar proyecto**: el nombre del proyecto grande, en rojo y negrita; «No se puede deshacer.» en negrita.
2. **Antes de borrar, dónde quitar sus clientes**: al abrir el modal se piden los agentes del proyecto
   (`OpenDeleteProjectDialogController`, con `GetProjectDetailService`) y se listan agente, host (nombre · sistema ·
   IP) y ruta de instalación (la que informa el siem-client desde la 0.4.0; si no, la por defecto del instalador, y si
   nunca conectó, se dice). Tras borrar, el aviso con los comandos de desinstalación sigue igual.

## 0.12.8 — 2026-11-26

1. **Monitores: filtros** encima de la tabla (en el front): texto (uuid, nombre, configuración o agente, sin tildes ni
   mayúsculas), ámbito (todos los agentes o uno), tipo y activo/inactivo, con «Limpiar filtros». Se vacían al cambiar
   de proyecto.
2. Columnas en orden UUID · Ámbito · Nombre · Tipo · Activo · Cada · Umbrales · Último valor · Acciones (fuera «#»);
   las acciones de la tabla de monitores son solo icono (editar, pausa/play, papelera; el nombre en el tooltip) para
   que la tabla quepa en la tarjeta.

## 0.12.7 — 2026-11-26

1. **Botones de las filas con color e icono** (convención de los admin): ver neutro con flecha/chevron, editar azul con
   lápiz, crear monitor y activar verde (+ / play), desactivar ámbar (pausa), borrar rojo con papelera y la confirmación
   en rojo relleno. Papelera también en «Borrar proyecto» y + en «Crear monitor para todos». Si no caben, bajan de dos
   en dos sin salirse de la tarjeta.
2. **Monitores**: uuid con prefijo `mon-` (antes `monitor-`; los locales migrados junto a `events.monitor_uuid` y
   `attributes.monitor_uuid`), como segunda columna antes de Tipo y sin «Copiar».
3. Descargas: pingüino para Linux y manzana para macOS en el selector de sistema; sin binarios publicados, el selector
   vacío ya no deja un punto suelto.

## 0.12.6 — 2026-11-26

1. Plegado el menú lateral no había forma de sacarlo (el botón de plegar está dentro del menú): ahora el botón ☰ de
   la barra superior aparece en escritorio con el menú plegado y lo despliega; en móvil sigue abriendo el cajón.

## 0.12.5 — 2026-11-26

1. **Selector de proyecto del menú con buscador** y lista A→Z (Enter elige el primero que coincide, Esc cierra).
   **Nunca se autoselecciona** (ni el primero ni al abrir el detalle de un proyecto): solo vale lo que se elige, y se
   recuerda en la pestaña.
2. Sin proyecto elegido: Agentes y Monitores van a la lista de proyectos, «Crear agente» a Descargas y «Crear monitor»
   abre el modal (ya fuera del detalle) con el proyecto por elegir.
3. Los desplegables de proyecto (alta de agente, de monitor para todos y Descargas) van A→Z, empiezan por
   «— elige proyecto —» y son obligatorios solo cuando se ven.
4. La fila de agentes vuelve a tener las acciones en una línea.

## 0.12.4 — 2026-11-26

1. El uuid de los proyectos nuevos empieza por `prj-` en vez de `project-` (`PROJECT_UUID_PREFIX`). Las claves
   foráneas van por `id`: los existentes se pueden renombrar sin romper nada (la BD local ya se migró a mano).

## 0.12.3 — 2026-11-26

1. Tablas de proyectos y agentes: fuera el botón «Copiar» de la columna UUID (aportaba poco y ensanchaba la tabla).

## 0.12.2 — 2026-11-26

1. **Menú en un solo nivel**: sección «Gestión» con Proyectos · Crear proyecto · selector de proyecto · Agentes ·
   Crear agente · Monitores · Crear monitor (con icono y alineados con Eventos); fuera «Proyecto en curso» y la doble
   anidación.
2. **Altas sin elegir antes un proyecto**: el alta de agente y la de monitor para todos los agentes traen un
   desplegable «Proyecto» con los existentes (por defecto, el que se ve); si se elige otro, al crear se va a ese
   proyecto (el token del agente sigue a la vista). El monitor de un agente conserva el proyecto de su agente.
   Sin ningún proyecto, «Crear agente/monitor» abren el alta de proyecto con un aviso.

## 0.12.1 — 2026-11-26

1. **Tarjetas del servidor con más vida**, como las de cifras de Oscar: sueltas sobre el fondo, etiqueta y pastilla de
   estado arriba, cifra grande, estado en color + subtítulo abajo e icono en un cuadro teñido; el tono sale del dato
   (fallidos > 0 rojo, pendientes > 0 ámbar, worker apagado rojo, sin eventos gris). Orden: lotes fallidos, lotes
   pendientes, tamaño de la BD, eventos guardados, retención, worker, versión. Fuera la hora del servidor (ya está en
   la barra); el arranque pasa a la tarjeta de versión.
2. Móvil: el menú lateral cerrado asomaba unos 20 px por la izquierda y tapaba el título.

## 0.12.0 — 2026-11-26

1. **Panel con la maqueta de un admin tipo Oscar** (unifato.com/oscar-tailwind, imitada con CSS propio: sin Tailwind ni
   dependencias): carril de iconos + menú lateral con secciones + barra superior; fondo gris claro, tarjetas blancas
   con cabecera (título numerado, subtítulo y filete), acento verde azulado `#0bb197`, Work Sans servida desde
   `public/fonts` (licencia OFL). Título de página (la última miga) a la izquierda y migas `GoSiem › …` a la derecha.
2. **Tema claro/oscuro con botón** en el carril (hasta tocarlo, el del sistema; se recuerda en el navegador) y menú
   lateral plegable; en estrecho, carril y menú son un cajón con botón en la barra.
3. **Submenú de Proyectos**: desplegable «Proyecto en curso» (autoseleccionado: el guardado o el primero) y acciones
   Proyectos · Crear proyecto · Agentes · Crear agente · Monitores · Crear monitor, como `?do=<acción>` que se ejecuta
   una vez tras pintar y se quita del hash. Botón «Crear» en la barra con los mismos atajos. Botón «Agentes y
   monitores» en cada fila de proyecto. Versión del backend al pie del menú.
4. **Documentación** (`#/docs`): qué es GoSiem, mapa agente → ingesta → cola → BD → panel, caso de uso paso a paso,
   tipos de monitor y gravedades.
5. **Descargas en 2 pasos**: 1 agente · 2 instalar, con el selector de sistema (con icono) dentro de instalar.
6. Nombre del agente en formato slug al crearlo (panel y Descargas). `make siem-up|siem-restart|siem-down` en la
   raíz del siem levantan, reinician y paran backend y agente juntos.

## 0.11.1 — 2026-11-18

1. Repaso DDD: el separador de las listas de `connections` (`,`) pasa de constante suelta del validador a
   `MonitorFieldsLimitEnum.LIST_SEPARATOR`. Sin cambio de comportamiento.

## 0.11.0 — 2026-11-18

1. **Monitor `connections`** (el siem-client pasa a ser el agente de red; lo enciende el backend, no el instalador):
   config `is_loopback_included`, `ignore_processes` e `ignore_ports` (hasta 50 de cada, como lista JSON o texto con
   comas; `MonitorFieldsValidator` los normaliza sin vacíos ni repetidos). `interval_seconds` es el muestreo, 30 s por
   defecto. Sin umbrales. Uno por agente (clave de recurso = el tipo), también con ámbito "todos los agentes". Los
   siem-client anteriores a la 0.5.0 lo ignoran con un aviso (no rompe su config).
2. **Evento `net_connection`** → source `network` (una por proceso). Gravedad en `EventSeverityResolver`:
   `is_unavailable` (sistema no soportado) warning; conexión entrante desde IP pública o puerto nuevo en escucha fuera de
   loopback, info; el resto (salientes, cierres, loopback, red local), debug. Lleva `monitor_uuid`: sale en los filtros
   de Eventos sin más.
3. **Panel**: el modal de monitores separa el intervalo (métricas y conexiones) de los umbrales (solo métricas) y trae
   los campos de conexiones; la tabla enseña su config y su intervalo.
4. CHECK de `monitor_type`, `event_type` y `source_type` editados en sus migraciones originales (sin migración nueva:
   no hay producción; la BD local se recreó).

## 0.10.0 — 2026-11-17

1. **Eventos — paginador de enlaces arriba del listado** (y repetido abajo): `← anteriores · página N · siguientes →` son
   enlaces con el hash de su página (se pueden abrir en otra pestaña), no botones; sin página anterior/siguiente el
   texto queda apagado. Pedir la página desde el de abajo sube al principio de la nueva.
2. **Eventos — velo de carga**: al cambiar de página, filtros o rango, la tabla anterior se atenúa con una barra que
   corre encima y el paginador dice "cargando…" hasta que llega la respuesta. El auto-refresco no lo enseña (misma
   consulta: parpadearía cada pocos segundos).
3. **Carpeta de instalación del agente `gosiem-client`** (antes `siem-client`): `/opt/gosiem-client`,
   `C:\programs\gosiem-client` y `/usr/local/gosiem-client` en los pasos de Descargas, en las rutas por defecto del
   comando de desinstalar (`ClientOsEnum`) y en los tests de `AgentHostDataSanitizer`. El comando de desinstalar borra
   la carpeta entera si se llama `gosiem-client` o `siem-client`: los agentes instalados antes siguen saliendo bien.

## 0.9.1 — 2026-11-16

1. **Seguridad — `host_os` y `client_path` saneados al ingestar** (`AgentHostDataSanitizer` + `AgentHostOsEnum` en el
   dominio de `agents`): el agente los informa de sí mismo y el panel monta con ellos el comando de desinstalar que el
   admin pega en un shell elevado. `host_os` fuera de `linux|windows|darwin` y una ruta que no sea absoluta y limpia
   para su SO (sin comillas, tampoco tipográficas, ni `$`, `;`, `&`…) se guardan vacías: el panel cae en la ruta por
   defecto. Test en `tests/modules/agents/domain/services`.
2. **Seguridad — front**: `ClientUninstallCommandBuilder` dobla también las comillas tipográficas U+2018-U+201B en el
   comando de PowerShell (PowerShell las toma como comilla simple: inyección por copiar y pegar).
3. Comentario de `AuthenticateDashboardService` al día: el token del panel lee y escribe (decía "solo lectura").
   Auditoría completa y reglas en el vault: `projects/siem/siem-security.md`.

## 0.9.0 — 2026-11-16

1. **Eventos es la pantalla de entrada**: `#/` (y un hash desconocido) lleva al visor. Menú reordenado: 1 Eventos ·
   2 Proyectos · 3 Descargas; la lista de proyectos pasa a `#/projects` (el detalle sigue en `#/projects/<uuid>`). El
   visor pierde su cabecera editorial: arranca en "1 - consulta". Hashes en `RouteHashEnum`.
2. **Filtros múltiples Proyecto → Agente → Monitor** en el visor: tres desplegables de casillas (`<details>`), con
   resumen ("Todos", el nombre o "3 agentes"). Encadenados: los proyectos marcados acotan los agentes que se ofrecen, y
   proyectos + agentes, los monitores (uno de "todos los agentes" vale para cualquier agente de su proyecto); al
   desmarcar se quita lo que deja de ser suyo. Viven en el hash como los demás filtros (`project_uuid=a,b`…), salen en
   las pastillas con su nombre y el auto-refresco no cierra el desplegable abierto. Clic fuera lo cierra.
3. API: filtro **`monitor_uuid`** (y `not_monitor_uuid`) en `GET /api/v1/events`, `/histogram` y `/facets`;
   `GET /api/v1/events/filter-options` → `{projects, agents, monitors}` (el catálogo entero, no solo lo que tiene
   eventos como las facetas). El front lo pide aparte, sin esperar a las facetas.
4. Columna **`events.monitor_uuid`** (copia de `attributes.monitor_uuid` al insertar, índice `(monitor_uuid,
   occurred_at)`; la migración rellena los eventos que ya había): filtrar con `json_extract` sobre `attributes`
   recorría la tabla (facetas de 5 a 9 s). Excluir un monitor conserva los eventos que no son de ninguno.
5. Índice **`events(occurred_at)`**: el visor sin filtros solo acota por fecha y hacía SCAN de la tabla.
6. **Prefijo `app_` en todas las tablas** (`app_projects`, `app_agents`, `app_sources`, `app_ingest_queue`,
   `app_events`, `app_monitors`) con una migración de `RENAME` (conserva datos; SQLite reescribe las FK). `migrations`,
   la del runner, se queda como está.
7. **El panel se llama GoSiem** y se ve: logo (el favicon en línea: pulso blanco sobre grafito con el punto ember) +
   «GoSiem» en la barra y en la entrada, y en el título de la pestaña. Fuera «siem · consola».
8. **Descargas, macOS: «3.4 Si falla en Mac»** (solo con macOS elegido): el binario se compila sin Mac y sin firma de
   Apple ni prueba en un Mac real, así que se explican los fallos esperables y su salida: Gatekeeper (`xattr` o «Abrir
   igualmente»), «Killed: 9» (firma ad hoc con `codesign`), «bad CPU type» (solo Apple Silicon), sin arranque con el
   sistema (aún sin LaunchDaemon), métricas del host «no disponible» (solo Linux) y «nunca visto» (`config-sync`).
   Textos en `DownloadsTextEnum`.
9. **Repaso DDD de todo el back y el front** (reglas del vault): literales a enums (`*LimitEnum`, `*KeyEnum`, `*TextEnum`,
   `HttpEnum`, `RequestMetadataKeyEnum`…), funciones sueltas a métodos, nombres sin abreviar y por CQS (`load…OrFail`,
   fuera `process…`), orden de imports, errores en inglés en `*MessageEnum` (el del rango a medida del visor ahora sale en
   inglés) y LF en tres ficheros que eran CRLF. Sin cambios de comportamiento, rutas, claves JSON ni SQL. Lo que queda,
   en `siem-tech-debt` §5.

## 0.8.0 — 2026-11-16

1. **Borrar proyecto en un modal**: botón rojo "Borrar proyecto" en la cabecera del detalle (junto a "ver sus eventos")
   y "Borrar" (rojo) en la tabla de la portada abren el mismo `<dialog>`, que pide escribir el nombre del proyecto. Se
   quitan el apartado "4 - borrar proyecto" del detalle y la confirmación en la fila de la tabla. La cabecera del
   detalle ya no enseña el uuid del proyecto (está en la url y en la tabla).
2. **Qué queda instalado**: al borrar se vuelve a la portada con un aviso que se queda hasta "Entendido": por cada
   agente, su servidor (host · SO · ip), la ruta de su ejecutable (Copiar) y el comando para desinstalarlo (bash:
   servicio systemd + carpeta; PowerShell: tarea programada + carpeta). Si el binario no está en una carpeta
   `siem-client` (p. ej. `/usr/local/bin`) se borra solo el binario, nunca la carpeta. Un agente que nunca conectó
   solo dice dónde estaría.
3. API: `DELETE /api/v1/projects/:project_uuid` devuelve `{project_uuid, project_name, agents: [{agent_name, host_name,
   host_os, host_ip, client_path}]}` (leídos antes de la cascada).
4. Columna `agents.client_path` (migración `20261116100000-add-client-path-to-agents.sql`, sin borrar la BD): ruta del
   ejecutable que el siem-client ≥ 0.4.0 manda en cada envío (`agent.client_path`); sale en el detalle del proyecto.
5. Portada sin cabecera editorial ("Lo que vigilan tus agentes, de un vistazo" + entradilla): arranca en "1 - servidor"
   bajo las migas, como el detalle de un proyecto.
6. Front: `ProjectDeleteDialogView` y `ProjectDeletedView` sustituyen a `ProjectDangerView`; un solo
   `DeleteProjectController` (fuera `DeleteListedProjectController` y `DELETE_LISTED_PROJECT_REQUESTED`); servicio de
   dominio `ClientUninstallCommandBuilder`. Botón `button-danger-fill`.

## 0.7.0 — 2026-11-16

1. **Crear monitor desde el agente**: botón "Crear monitor" en las acciones de cada fila de agentes; abre un modal
   (`<dialog>` nativo, patrón task-js) con el agente fijado. En "monitores", "Crear monitor para todos los agentes"
   abre el mismo modal para los generales (`agent_uuid` vacío), y "Editar" también edita en el modal. Se quita el
   formulario fijo del apartado 4 y el select de ámbito: el ámbito lo decide desde dónde se abre y no se cambia al
   editar (como el tipo). "Borrar proyecto" pasa a ser el apartado 4.
2. **Monitores repetidos**: además del nombre (único por proyecto), no puede haber dos monitores que vigilen el mismo
   recurso en un agente que aplicaría los dos. Recurso: cpu, memoria y gpu, uno por agente · disco, la ruta · red, la
   interfaz · carpeta, ruta + glob · log, ruta + glob + regex. Rutas sin separador final y, las de Windows, sin
   distinguir mayúsculas. Uno de "todos" choca con cualquiera del proyecto; uno de un agente, con los suyos y con los
   de todos. El modal avisa mientras se escribe (con el monitor que choca) y no deja enviar; la API responde 409
   (`POST` y `PUT`). Servicio de dominio `MonitorResourceKeyer` (Go, con tests) y su gemelo `MonitorDuplicateFinder`
   (front).

## 0.6.0 — 2026-11-16

1. **Proyectos en tabla CRUD** (patrón task-js) en lugar de tarjetas: columnas ID, UUID (con Copiar), proyecto (nombre
   con su semáforo y la descripción debajo; si es larga, recortada y entera en el tooltip), warnings, errores y
   críticos de 24 h, y acciones (Editar, Borrar). Filtros en el front: texto (id, uuid, nombre, descripción; con
   debounce) y salud; contador "(2 de 4)". Filtros y confirmación pendiente sobreviven al auto-refresco.
2. Formulario **plegable** "Nuevo proyecto", el mismo para editar ("Editar proyecto #3", uuid oculto, "Cancelar
   edición"): foco en el nombre al desplegar y Ctrl+Enter guarda. Descripción en textarea (hasta 500).
3. Borrar desde la tabla con confirmación en la fila ("Sí, borrar"); se queda en la portada. El borrado desde el
   detalle (escribiendo el nombre) sigue igual.
4. API: `PUT /api/v1/projects/:project_uuid` `{project_name, project_description}` (404 si no existe, 409 si el nombre
   es de otro proyecto; cambiar solo mayúsculas vale). `GET /api/v1/dashboard` añade `project_id` a cada proyecto.
5. Front: la tabla es del módulo Projects (escucha `DASHBOARD_RENDERED`); Dashboard solo pinta el servidor. Casos de
   uso nuevos `UpdateProject` y `FilterProjects`; borrar desde la lista es su propio controller
   (`DeleteListedProjectController`), sin flag. Componente `TextFormatter` para los `{0}` de los textos.
6. **Agentes en tabla CRUD**, igual que proyectos, en el detalle de un proyecto: ID, UUID (Copiar), agente (nombre con
   su estado; host y último latido debajo), warnings, errores y críticos de 24 h, acciones (Ver detalle, Editar,
   Borrar). "Ver detalle" despliega bajo la fila lo que antes era la tarjeta: latido, host, cliente y la tabla de sus
   fuentes. Filtros en el front (texto en id, uuid, nombre, host, ip y versión; estado). Filas abiertas, filtros y
   confirmación sobreviven al auto-refresco; al cambiar de proyecto se vacían.
7. Formulario plegable "Nuevo agente" que también edita ("Editar agente #4"): nombre, latido y, en edición, **Activo**
   (desactivado, su token recibe 401 hasta reactivarlo; no se borra). El token del alta se sigue enseñando una vez.
8. API: `PUT /api/v1/agents/:agent_uuid` `{agent_name, heartbeat_interval_seconds, is_enabled}` (404, 409 si el nombre
   es de otro agente del proyecto). `GET /api/v1/projects/:uuid` añade `agent_id` e `is_enabled` a cada agente.
9. **Migas de pan** en todas las pantallas (Proyectos · Proyectos / <nombre> · Eventos · Descargas), en lugar de los
   eyebrow y del "← Proyectos"; las pinta `NavigationView` y el detalle las completa con el nombre.
10. Fix: el front validaba el latido entre 5 y 3600 s y el nombre desde 1 carácter, pero la API exige 10-86400 s y 3-100
    caracteres (un latido de 5 pasaba el front y la API lo rechazaba). Ahora los límites viven en `AgentFieldsEnum`.
11. Detalle de proyecto renumerado: 2 agentes (con su formulario), 3 monitores, 4 nuevo monitor, 5 borrar proyecto.

## 0.5.1 — 2026-11-16

1. Ejemplos neutros: el placeholder de "nuevo proyecto" y la ayuda de `project-create` dicen `Mi app` en vez de
   un producto de Lazarus.

## 0.5.0 — 2026-11-16

1. **Rediseño UI/UX del panel** con el lenguaje de Ventriloc (refero.design): casi monocromo (grafito sobre blanco,
   superficies ash/fog/ivory) con un único acento naranja Ember y latón como secundario; sin sombras ni bordes de caja.
2. Barra lateral oscura sustituida por una **cabecera**: marca a la izquierda, menú en pastilla al centro, refresco y
   "Salir" a la derecha; contenido centrado a 1200 px.
3. Cada pantalla abre con una **cabecera editorial** (titular grande + entradilla); en Eventos es compacta, en una línea,
   para que consulta, histograma y tabla queden en el primer pliegue.
4. Botones rectos (grafito relleno o contorno), tarjetas de datos de radio 20 (cifras del servidor, proyectos,
   histograma), paneles con radio asimétrico, pastillas de estado y filtros redondeadas, tablas sin caja con filetes.
5. Gravedades en escala cálida (gris → latón → ember → rojo tostado) que mantienen la forma de cada pastilla; tema oscuro
   cálido por tokens. Solo `index.html` y `siem.css`: ids y clases que usa el JS, sin cambios.
6. Visor de eventos con **un solo scroll** (el de la página): la tabla ya no tiene altura máxima con scroll propio y
   su cabecera se pega bajo la barra superior (`--topbar-h`); en estrecho vuelve el desplazamiento horizontal. Fix: el
   recorte a 2 líneas del mensaje iba en el `<td>` (dejaba de ser celda, asomaba media línea y descuadraba la fila):
   ahora va en un `div` interior.
7. **Favicon** de observabilidad (pulso blanco sobre grafito con el punto ember): `public/favicon.svg` y `public/favicon.ico`
   (16/32/48 px, generado del SVG); antes `GET /favicon.ico` daba 404.
8. Descargas: instalación asistida (`install.sh`) en el paso 3, trabajo previo que no había subido versión.

## 0.4.0 — 2026-11-15

1. **Panel con escritura** (Bearer del dashboard): `POST /api/v1/projects`, `DELETE /api/v1/projects/:uuid`,
   `POST /api/v1/projects/:uuid/agents` (devuelve el `api_token` una vez), `DELETE /api/v1/agents/:uuid`.
2. **Monitores** (recursos a vigilar por proyecto, módulo `monitors`, tabla `monitors`): `cpu`, `memory`, `disk`, `gpu`,
   `network`, `folder`, `log_pattern`, con umbrales warning/critical. CRUD desde el panel y `GET /api/v1/agent-config`
   (Bearer del agente) para que el agente los descargue.
3. Evento `host_metric` (fuente `metric`): la gravedad sale de los umbrales del monitor, que pone el backend al
   procesar el lote (por `attributes.monitor_uuid`); lo que mande el agente en esas claves se descarta.
4. **Visor tipo Kibana**: filtros con rango `from`/`to`, varios valores por campo e inversos (`not_<campo>`),
   `source_type`; `GET /api/v1/events/histogram` (barras por tramo y gravedad) y `GET /api/v1/events/facets` (top de
   valores por campo, con el parámetro por el que se filtra).
5. **Descargas**: `GET /api/v1/downloads` lista los binarios del agente de `public/downloads/` (tamaño, sha256) y la
   url de ingesta; se sirven en `/downloads/<fichero>` sin token.
6. Front: rediseño, altas desde el panel, visor con histograma, facetas y pastillas de filtro, pantalla de descargas
   con instrucciones de instalación copiables.
7. Migraciones originales cambiadas otra vez (sin producción): hay que borrar la BD local.

## 0.3.0 — 2026-11-15

1. Eventos de Docker: tipos `docker_state`, `docker_stats`, `docker_event`, `docker_log`; fuentes `docker`, `docker_stats`,
   `docker_log`; columna `events.attributes` (JSON, máx. 4000 bytes) que la API devuelve como objeto. Migraciones
   originales cambiadas (sin producción): hay que borrar la BD local.
2. Gravedad de Docker en `EventSeverityResolver`: OOM o `dead` critical; parado con exit ≠ 0 o `unhealthy` error; parado
   con exit 0, reiniciando o reiniciado warning; recursos debug salvo memoria ≥ 85 % (warning) / ≥ 95 % (error) o
   cpu ≥ 90 % (warning); daemon: `oom` critical, `die` con exit ≠ 0 error, `kill` warning.
3. Front: los tipos nuevos en el filtro del visor de eventos.

## 0.2.0 — 2026-11-15

1. Front rehecho con el patrón de `task-js` (maestro de los fronts): `public/js/Modules/{Shared,Session,Dashboard,Events}`
   con casos de uso (`Dto` + `ResultDto` + `Service`), enums, excepciones, controllers por evento (`Dispatcher`/
   `Subscriber`), repositorios `*ReaderHttpRepository` y vistas con referencias al DOM; `index.html` con secciones fijas.
2. Fechas siempre en UTC, formato `YYYY-MM-DD HH:MM:SS` (24 h): ya no se pasan a la hora local del navegador; los
   "hace X" van al lado. La portada añade la hora del servidor y la de arranque.
3. Un refresco fallido (backend caído) deja lo último pintado con el error encima y sigue reintentando cada 10 s.

## 0.1.0 — 2026-11-15

1. Primera versión, esqueleto de `task-go`: módulos `projects`, `agents`, `ingest`, `events`, `dashboard` (+ `devops`,
   `mailer`, `shared`).
2. `POST /api/v1/ingest-batches` (Bearer del agente): latido + lote crudo a `ingest_queue`, 202; un reenvío con el mismo
   `batch_uuid` no duplica.
3. Worker en la API (cada `APP_QUEUE_WORKER_INTERVAL_SECONDS`): cola → `events` + `sources`, una transacción por lote,
   3 intentos y `failed`.
4. Dashboard en `/` (token `APP_DASHBOARD_TOKEN`): servidor, semáforo por proyecto, agentes y fuentes, visor de eventos.
5. Consola: `project-create`, `agent-create`, `ingest-queue-process`, `events-purge`, `run-migrations`.
6. SQLite en WAL; log de SQL solo con `APP_DEBUG=1`.
