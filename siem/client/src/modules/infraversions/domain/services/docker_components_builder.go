package services

import (
    "net/netip"
    "slices"
    "strings"

    sharedservices "siem-client/src/modules/shared/domain/services"

    dockerenums "siem-client/src/modules/docker/domain/enums"

    "siem-client/src/modules/infraversions/domain/enums"
    "siem-client/src/modules/infraversions/domain/entities"
)

// DockerComponentsBuilder las piezas de infra de un contenedor en marcha, a partir de su inspect
// (GET /containers/{id}/json ya decodificado):
//   - una por cada variable *_VERSION conocida de su entorno (VersionEnvProductEnum): php:8.3-fpm deja PHP_VERSION.
//   - la de su imagen, si es un producto conocido que no ha salido ya por el entorno (traefik), o si no ha salido
//     nada (una imagen propia sin variables: al menos se ve que esta ahi). Version de la etiqueta OCI o del tag.
//
// Expuesto = publica algun puerto en una IP que no es loopback, o usa la red del host (no se sabe que escucha: se
// cuenta como expuesto, por prudencia). Un contenedor parado no se ve desde fuera: no sale.
type DockerComponentsBuilder struct {
    versionTextParser *VersionTextParser
}

func DockerComponentsBuilderGetInstance() *DockerComponentsBuilder {
    return &DockerComponentsBuilder{versionTextParser: VersionTextParserGetInstance()}
}

func (b *DockerComponentsBuilder) GetComponentEntities(inspect map[string]any) []*entities.InfraComponentEntity {
    state, _ := inspect[dockerenums.DockerInspectKeyEnum.STATE].(map[string]any)
    if isRunning, _ := state[dockerenums.DockerInspectKeyEnum.RUNNING].(bool); !isRunning {
        return []*entities.InfraComponentEntity{}
    }
    containerConfig, _ := inspect[dockerenums.DockerInspectKeyEnum.CONFIG].(map[string]any)
    containerName := strings.TrimPrefix(sharedservices.GetTrimmedString(inspect, dockerenums.DockerInspectKeyEnum.NAME), dockerenums.INSPECT_NAME_PREFIX)
    image := sharedservices.GetTrimmedString(containerConfig, dockerenums.DockerInspectKeyEnum.IMAGE)
    ports, isExposed := b.getPortsAndIsExposed(inspect)

    basePrimitives := map[string]any{
        enums.InfraComponentAttributeEnum.ORIGIN:     enums.InfraComponentOriginEnum.DOCKER,
        enums.InfraComponentAttributeEnum.NAME:       containerName,
        enums.InfraComponentAttributeEnum.IMAGE:      image,
        enums.InfraComponentAttributeEnum.IS_EXPOSED: isExposed,
        enums.InfraComponentAttributeEnum.PORTS:      ports,
    }

    componentEntities := []*entities.InfraComponentEntity{}
    envProducts := []string{}
    for _, envVariable := range b.getEnvVariables(containerConfig) {
        envName, envValue, _ := strings.Cut(envVariable, enums.DockerImageEnum.ENV_SEPARATOR)
        product, isKnown := enums.VersionEnvProductEnum[envName]
        if !isKnown || slices.Contains(envProducts, product) {
            continue
        }
        envProducts = append(envProducts, product)
        componentEntities = append(componentEntities, b.getComponentEntity(
            basePrimitives, product, b.getEnvVersion(envValue), enums.VersionSourceEnum.ENV_PREFIX+envName,
        ))
    }

    imagePath, imageTag := b.getImagePathAndTag(image)
    imageProduct, isKnownImage := b.getImageProduct(imagePath)
    if imageProduct == "" || slices.Contains(envProducts, imageProduct) || (!isKnownImage && len(envProducts) > 0) {
        return componentEntities
    }
    version, versionSource := b.getImageVersionAndSource(containerConfig, imageProduct, isKnownImage, imageTag)
    return append(componentEntities, b.getComponentEntity(basePrimitives, imageProduct, version, versionSource))
}

func (b *DockerComponentsBuilder) getComponentEntity(basePrimitives map[string]any, product string, version string, versionSource string) *entities.InfraComponentEntity {
    primitives := sharedservices.MergePrimitives(basePrimitives, map[string]any{
        enums.InfraComponentAttributeEnum.PRODUCT:        product,
        enums.InfraComponentAttributeEnum.VERSION:        version,
        enums.InfraComponentAttributeEnum.VERSION_SOURCE: versionSource,
    })
    if version == "" {
        primitives[enums.InfraComponentAttributeEnum.VERSION_SOURCE] = ""
    }
    return entities.InfraComponentEntityFromPrimitives(primitives)
}

func (b *DockerComponentsBuilder) getEnvVariables(containerConfig map[string]any) []string {
    rawEnv, _ := containerConfig[dockerenums.DockerInspectKeyEnum.ENV].([]any)
    envVariables := []string{}
    for _, rawVariable := range rawEnv {
        envVariables = append(envVariables, sharedservices.ToString(rawVariable))
    }
    return envVariables
}

// getEnvVersion PG_VERSION "16.2-1.pgdg120+1" -> 16.2; un numero suelto ("16") tambien vale aqui.
func (b *DockerComponentsBuilder) getEnvVersion(envValue string) string {
    if version := b.versionTextParser.GetVersionFromText(envValue); version != "" {
        return version
    }
    return b.versionTextParser.GetVersionFromTag(envValue)
}

// getImagePathAndTag "registry.local:5000/eduardoaf/web:1.2@sha256:..." -> ("eduardoaf/web", "1.2"); sin registro,
// "mssql/server" se queda tal cual (el registro es el primer tramo si lleva un punto, dos puntos o es localhost). Una
// imagen por id (sha256:...) no tiene ni nombre ni tag.
func (b *DockerComponentsBuilder) getImagePathAndTag(image string) (string, string) {
    image, _, _ = strings.Cut(image, enums.DockerImageEnum.DIGEST_SEPARATOR)
    if strings.HasPrefix(image, enums.DockerImageEnum.IMAGE_ID_PREFIX) {
        return "", ""
    }
    imagePath, tag := image, ""
    if colonIndex := strings.LastIndex(image, enums.DockerImageEnum.TAG_SEPARATOR); colonIndex > strings.LastIndex(image, enums.DockerImageEnum.PATH_SEPARATOR) {
        imagePath, tag = image[:colonIndex], image[colonIndex+1:]
    }
    if firstSegment, rest, hasSlash := strings.Cut(imagePath, enums.DockerImageEnum.PATH_SEPARATOR); hasSlash && (strings.ContainsAny(firstSegment, enums.DockerImageEnum.REGISTRY_MARKS) || firstSegment == enums.DockerImageEnum.LOCALHOST_REGISTRY) {
        imagePath = rest
    }
    return strings.ToLower(strings.TrimPrefix(imagePath, enums.DockerImageEnum.OFFICIAL_IMAGE_PREFIX)), tag
}

// getImageProduct el producto conocido por el nombre entero (mssql/server) o por su ultimo tramo (traefik); si no es
// conocido, el ultimo tramo tal cual (n8n) y false.
func (b *DockerComponentsBuilder) getImageProduct(imagePath string) (string, bool) {
    if product, isKnown := enums.ImageProductEnum[imagePath]; isKnown {
        return product, true
    }
    lastSegment := imagePath
    if slashIndex := strings.LastIndex(imagePath, enums.DockerImageEnum.PATH_SEPARATOR); slashIndex >= 0 {
        lastSegment = imagePath[slashIndex+1:]
    }
    if product, isKnown := enums.ImageProductEnum[lastSegment]; isKnown {
        return product, true
    }
    return lastSegment, false
}

// getImageVersionAndSource la etiqueta propia del producto si la tiene (mssql: com.microsoft.version). Si no, en un
// producto conocido manda la etiqueta OCI (traefik la pone bien) y luego el tag; en una imagen desconocida, al reves:
// su etiqueta OCI suele ser la heredada de la base (ubuntu 22.04) y el tag dice mas. latest no es una version.
func (b *DockerComponentsBuilder) getImageVersionAndSource(containerConfig map[string]any, imageProduct string, isKnownImage bool, imageTag string) (string, string) {
    labels, _ := containerConfig[dockerenums.DockerInspectKeyEnum.LABELS].(map[string]any)
    if productLabel := enums.ImageVersionLabelEnum[imageProduct]; productLabel != "" {
        if version := b.versionTextParser.GetVersionFromTag(sharedservices.GetTrimmedString(labels, productLabel)); version != "" {
            return version, enums.VersionSourceEnum.LABEL
        }
    }
    labelVersion := b.versionTextParser.GetVersionFromTag(sharedservices.GetTrimmedString(labels, enums.OCI_VERSION_LABEL))
    tagVersion := b.versionTextParser.GetVersionFromTag(imageTag)
    switch {
    case isKnownImage && labelVersion != "":
        return labelVersion, enums.VersionSourceEnum.LABEL
    case tagVersion != "":
        return tagVersion, enums.VersionSourceEnum.TAG
    case labelVersion != "":
        return labelVersion, enums.VersionSourceEnum.LABEL
    }
    return "", ""
}

// getPortsAndIsExposed los puertos publicados ("0.0.0.0:443->443/tcp"); expuesto si alguno no es de loopback. Con la
// red del host, ["host-network"] y expuesto.
func (b *DockerComponentsBuilder) getPortsAndIsExposed(inspect map[string]any) ([]string, bool) {
    hostConfig, _ := inspect[dockerenums.DockerInspectKeyEnum.HOST_CONFIG].(map[string]any)
    if sharedservices.GetTrimmedString(hostConfig, dockerenums.DockerInspectKeyEnum.NETWORK_MODE) == enums.DockerImageEnum.HOST_NETWORK_MODE {
        return []string{enums.InfraFormatEnum.HOST_NETWORK_PORT}, true
    }
    networkSettings, _ := inspect[dockerenums.DockerInspectKeyEnum.NETWORK_SETTINGS].(map[string]any)
    portBindings, _ := networkSettings[dockerenums.DockerInspectKeyEnum.PORTS].(map[string]any)

    ports := []string{}
    isExposed := false
    for containerPort, rawBindings := range portBindings {
        bindings, _ := rawBindings.([]any)
        for _, rawBinding := range bindings {
            binding, _ := rawBinding.(map[string]any)
            hostIp := sharedservices.GetTrimmedString(binding, dockerenums.DockerInspectKeyEnum.HOST_IP)
            if hostIp == "" {
                hostIp = enums.DockerImageEnum.ANY_IPV4
            }
            if !b.isLoopbackIp(hostIp) {
                isExposed = true
            }
            if strings.Contains(hostIp, enums.DockerImageEnum.IPV6_SEPARATOR) {
                hostIp = enums.DockerImageEnum.IPV6_OPEN + hostIp + enums.DockerImageEnum.IPV6_CLOSE
            }
            ports = append(ports, sharedservices.Tr(enums.InfraFormatEnum.DOCKER_PORT, hostIp, sharedservices.GetTrimmedString(binding, dockerenums.DockerInspectKeyEnum.HOST_PORT), containerPort))
        }
    }
    return ports, isExposed
}

func (b *DockerComponentsBuilder) isLoopbackIp(ip string) bool {
    addr, err := netip.ParseAddr(strings.Trim(ip, enums.DockerImageEnum.IPV6_OPEN+enums.DockerImageEnum.IPV6_CLOSE))
    return err == nil && addr.IsLoopback()
}
