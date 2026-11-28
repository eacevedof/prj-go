package entities

import (
    "slices"
    "strings"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/infraversions/domain/enums"
)

// InfraComponentEntity una pieza de infra del host con su version: un producto dentro de un contenedor, un programa
// que escucha en un puerto o el propio sistema. version vacia = no se ha podido saber. isExposed = escucha (o publica
// un puerto) en una IP que no es loopback: se ve desde fuera de la maquina.
type InfraComponentEntity struct {
    origin        string
    product       string
    version       string
    versionSource string
    name          string
    image         string
    exe           string
    isExposed     bool
    ports         []string
}

// InfraComponentEntityFromPrimitives claves de InfraComponentAttributeEnum (tambien lo guardado en el estado; ports
// llega como []any si sale de un JSON).
func InfraComponentEntityFromPrimitives(primitives map[string]any) *InfraComponentEntity {
    isExposed, _ := primitives[enums.InfraComponentAttributeEnum.IS_EXPOSED].(bool)
    infraComponentEntity := &InfraComponentEntity{
        origin:        sharedservices.GetTrimmedString(primitives, enums.InfraComponentAttributeEnum.ORIGIN),
        product:       strings.ToLower(sharedservices.GetTrimmedString(primitives, enums.InfraComponentAttributeEnum.PRODUCT)),
        version:       sharedservices.GetTrimmedString(primitives, enums.InfraComponentAttributeEnum.VERSION),
        versionSource: sharedservices.GetTrimmedString(primitives, enums.InfraComponentAttributeEnum.VERSION_SOURCE),
        name:          sharedservices.GetTrimmedString(primitives, enums.InfraComponentAttributeEnum.NAME),
        image:         sharedservices.GetTrimmedString(primitives, enums.InfraComponentAttributeEnum.IMAGE),
        exe:           sharedservices.GetTrimmedString(primitives, enums.InfraComponentAttributeEnum.EXE),
        isExposed:     isExposed,
    }
    infraComponentEntity.ports = infraComponentEntity.getSortedPorts(primitives[enums.InfraComponentAttributeEnum.PORTS])
    return infraComponentEntity
}

// getSortedPorts los puertos sin vacios ni repetidos y ordenados (el diff no ve cambios por el orden).
func (e *InfraComponentEntity) getSortedPorts(rawPortsValue any) []string {
    rawPorts := []string{}
    switch typedValue := rawPortsValue.(type) {
    case []string:
        rawPorts = append(rawPorts, typedValue...)
    case []any:
        for _, rawPort := range typedValue {
            rawPorts = append(rawPorts, sharedservices.ToString(rawPort))
        }
    }
    cleanPorts := []string{}
    for _, port := range rawPorts {
        if port = strings.TrimSpace(port); port != "" && !slices.Contains(cleanPorts, port) {
            cleanPorts = append(cleanPorts, port)
        }
    }
    slices.Sort(cleanPorts)
    return cleanPorts
}

// ToPrimitives lo que viaja en los attributes del evento y lo que se guarda en state/infra-versions.json.
func (e *InfraComponentEntity) ToPrimitives() map[string]any {
    return map[string]any{
        enums.InfraComponentAttributeEnum.ORIGIN:         e.origin,
        enums.InfraComponentAttributeEnum.PRODUCT:        e.product,
        enums.InfraComponentAttributeEnum.VERSION:        e.version,
        enums.InfraComponentAttributeEnum.VERSION_SOURCE: e.versionSource,
        enums.InfraComponentAttributeEnum.NAME:           e.name,
        enums.InfraComponentAttributeEnum.IMAGE:          e.image,
        enums.InfraComponentAttributeEnum.EXE:            e.exe,
        enums.InfraComponentAttributeEnum.IS_EXPOSED:     e.isExposed,
        enums.InfraComponentAttributeEnum.PORTS:          slices.Clone(e.ports),
    }
}

// GetKey identifica el componente entre dos pasadas: origen + donde vive (contenedor o ejecutable) + producto. Si se
// actualiza la imagen de un contenedor con el mismo nombre, es el mismo componente con otra version (changed).
func (e *InfraComponentEntity) GetKey() string {
    place := e.name
    if e.origin == enums.InfraComponentOriginEnum.NATIVE && e.exe != "" {
        place = e.exe
    }
    return strings.Join([]string{e.origin, place, e.product}, enums.InfraFormatEnum.KEY_SEPARATOR)
}

// GetCopyWithVersion una copia de la pieza con otra version (la del estado anterior cuando ahora no se ha podido leer).
func (e *InfraComponentEntity) GetCopyWithVersion(version string, versionSource string) *InfraComponentEntity {
    clone := *e
    clone.ports = slices.Clone(e.ports)
    clone.version = version
    clone.versionSource = versionSource
    return &clone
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

func (e *InfraComponentEntity) GetPorts() []string {
    return slices.Clone(e.ports)
}

func (e *InfraComponentEntity) IsDocker() bool {
    return e.origin == enums.InfraComponentOriginEnum.DOCKER
}

// IsDockerManaged la pieza depende de que Docker responda: un contenedor o el propio motor (una pieza del sistema con
// producto docker). Si Docker no contesta, estas se dan por iguales que en la pasada anterior.
func (e *InfraComponentEntity) IsDockerManaged() bool {
    isEngine := e.origin == enums.InfraComponentOriginEnum.SYSTEM && e.product == enums.InfraProductEnum.DOCKER
    return e.IsDocker() || isEngine
}

func (e *InfraComponentEntity) IsNative() bool {
    return e.origin == enums.InfraComponentOriginEnum.NATIVE
}
