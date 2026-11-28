package entities

import (
    "strings"

    sharedservices "siem-backend/src/modules/shared/domain/services"

    eventsenums "siem-backend/src/modules/events/domain/enums"

    "siem-backend/src/modules/cves/domain/enums"
)

// InfraComponentEntity una pieza de infra de un agente tal como la manda el monitor infra_versions (evento
// infra_component): producto, version, donde vive y si se ve desde fuera. Es una fila de app_infra_components.
type InfraComponentEntity struct {
    projectId     int
    agentId       int
    origin        string
    product       string
    version       string
    versionSource string
    name          string
    image         string
    exe           string
    isExposed     bool
    ports         []string
    seenAt        string
}

// InfraComponentEntityFromEventAttributes los attributes del evento ya decodificados (ports como []any).
func InfraComponentEntityFromEventAttributes(projectId int, agentId int, attributes map[string]any, seenAt string) *InfraComponentEntity {
    ports := []string{}
    rawPorts, _ := attributes[eventsenums.InfraComponentAttributeEnum.PORTS].([]any)
    for _, rawPort := range rawPorts {
        if port := strings.TrimSpace(sharedservices.ToString(rawPort)); port != "" {
            ports = append(ports, port)
        }
    }
    return &InfraComponentEntity{
        projectId:     projectId,
        agentId:       agentId,
        origin:        sharedservices.GetTrimmedString(attributes, eventsenums.InfraComponentAttributeEnum.ORIGIN),
        product:       strings.ToLower(sharedservices.GetTrimmedString(attributes, eventsenums.InfraComponentAttributeEnum.PRODUCT)),
        version:       sharedservices.GetTrimmedString(attributes, eventsenums.InfraComponentAttributeEnum.VERSION),
        versionSource: sharedservices.GetTrimmedString(attributes, eventsenums.InfraComponentAttributeEnum.VERSION_SOURCE),
        name:          sharedservices.GetTrimmedString(attributes, eventsenums.InfraComponentAttributeEnum.NAME),
        image:         sharedservices.GetTrimmedString(attributes, eventsenums.InfraComponentAttributeEnum.IMAGE),
        exe:           sharedservices.GetTrimmedString(attributes, eventsenums.InfraComponentAttributeEnum.EXE),
        isExposed:     sharedservices.ToInt(attributes[eventsenums.InfraComponentAttributeEnum.IS_EXPOSED]) == 1,
        ports:         ports,
        seenAt:        strings.TrimSpace(seenAt),
    }
}

// GetComponentKey la misma clave que usa el agente entre dos pasadas: origen|donde|producto (donde = el ejecutable si
// es un programa nativo con exe; si no, el nombre del contenedor o del sistema).
func (e *InfraComponentEntity) GetComponentKey() string {
    place := e.name
    if e.origin == eventsenums.InfraComponentAttributeValueEnum.ORIGIN_NATIVE && e.exe != "" {
        place = e.exe
    }
    return strings.Join([]string{e.origin, place, e.product}, enums.CvesKeySeparatorEnum.COMPONENT_KEY)
}

// IsValid sin origen o sin producto no se puede guardar (un evento mal formado no tumba el lote: se ignora).
func (e *InfraComponentEntity) IsValid() bool {
    return e.origin != "" && e.product != ""
}

func (e *InfraComponentEntity) GetProjectId() int {
    return e.projectId
}

func (e *InfraComponentEntity) GetAgentId() int {
    return e.agentId
}

func (e *InfraComponentEntity) GetOrigin() string {
    return e.origin
}

func (e *InfraComponentEntity) GetProduct() string {
    return e.product
}

func (e *InfraComponentEntity) GetVersion() string {
    return e.version
}

func (e *InfraComponentEntity) GetVersionSource() string {
    return e.versionSource
}

func (e *InfraComponentEntity) GetName() string {
    return e.name
}

func (e *InfraComponentEntity) GetImage() string {
    return e.image
}

func (e *InfraComponentEntity) GetExe() string {
    return e.exe
}

func (e *InfraComponentEntity) IsExposed() bool {
    return e.isExposed
}

// GetPorts los puertos publicados ("0.0.0.0:6379->6379/tcp"); el writer los guarda como lista JSON (columna ports).
func (e *InfraComponentEntity) GetPorts() []string {
    return e.ports
}

func (e *InfraComponentEntity) GetSeenAt() string {
    return e.seenAt
}
