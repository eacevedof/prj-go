package services

import (
    "bufio"
    "strings"

    "siem-client/src/modules/infraversions/domain/enums"
    "siem-client/src/modules/infraversions/domain/entities"
)

// SystemComponentsBuilder las piezas del propio sistema: la distribucion (de /etc/os-release: product = su ID, p. ej.
// ubuntu 24.04), el kernel (linux 6.8.0-45-generic) y el motor de Docker si responde. No se ven desde fuera por si
// mismas (lo expuesto sale por sus programas): is_exposed false.
type SystemComponentsBuilder struct{}

func SystemComponentsBuilderGetInstance() *SystemComponentsBuilder {
    return &SystemComponentsBuilder{}
}

// GetComponentEntities lo que venga vacio no sale (sin os-release, sin kernel, sin Docker).
func (b *SystemComponentsBuilder) GetComponentEntities(osReleaseText string, kernelRelease string, dockerVersion string) []*entities.InfraComponentEntity {
    componentEntities := []*entities.InfraComponentEntity{}
    osRelease := b.getOsRelease(osReleaseText)
    if osId := strings.ToLower(osRelease[enums.OsReleaseKeyEnum.ID]); osId != "" {
        osName := osRelease[enums.OsReleaseKeyEnum.PRETTY_NAME]
        if osName == "" {
            osName = osId
        }
        componentEntities = append(componentEntities, b.getComponentEntity(osId, osRelease[enums.OsReleaseKeyEnum.VERSION_ID], enums.VersionSourceEnum.OS_RELEASE, osName))
    }
    if kernelRelease = strings.TrimSpace(kernelRelease); kernelRelease != "" {
        componentEntities = append(componentEntities, b.getComponentEntity(enums.InfraProductEnum.LINUX, kernelRelease, enums.VersionSourceEnum.KERNEL, enums.InfraProductEnum.LINUX))
    }
    if dockerVersion = strings.TrimSpace(dockerVersion); dockerVersion != "" {
        componentEntities = append(componentEntities, b.getComponentEntity(enums.InfraProductEnum.DOCKER, dockerVersion, enums.VersionSourceEnum.DOCKER_API, enums.SystemComponentNameEnum.DOCKER_ENGINE))
    }
    return componentEntities
}

func (b *SystemComponentsBuilder) getComponentEntity(product string, version string, versionSource string, name string) *entities.InfraComponentEntity {
    if version == "" {
        versionSource = ""
    }
    return entities.InfraComponentEntityFromPrimitives(map[string]any{
        enums.InfraComponentAttributeEnum.ORIGIN:         enums.InfraComponentOriginEnum.SYSTEM,
        enums.InfraComponentAttributeEnum.PRODUCT:        product,
        enums.InfraComponentAttributeEnum.VERSION:        version,
        enums.InfraComponentAttributeEnum.VERSION_SOURCE: versionSource,
        enums.InfraComponentAttributeEnum.NAME:           name,
        enums.InfraComponentAttributeEnum.IS_EXPOSED:     false,
    })
}

// getOsRelease las lineas CLAVE=valor de os-release, sin comillas.
func (b *SystemComponentsBuilder) getOsRelease(osReleaseText string) map[string]string {
    osRelease := map[string]string{}
    scanner := bufio.NewScanner(strings.NewReader(osReleaseText))
    for scanner.Scan() {
        key, value, isPair := strings.Cut(strings.TrimSpace(scanner.Text()), enums.OsReleaseKeyEnum.KEY_VALUE_SEPARATOR)
        if !isPair || strings.HasPrefix(key, enums.OsReleaseKeyEnum.COMMENT_PREFIX) {
            continue
        }
        osRelease[key] = strings.Trim(strings.TrimSpace(value), enums.OsReleaseKeyEnum.VALUE_QUOTES)
    }
    return osRelease
}
