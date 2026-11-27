package services

import (
    "strings"

    "siem-client/src/modules/infraversions/domain/enums"
    "siem-client/src/modules/infraversions/domain/entities"
)

// NativeComponentBuilder la pieza de infra de un programa del host que escucha en un puerto. Solo los programas de
// NativeProgramRuleEnum se ejecutan para pedirles la version; el resto sale igual (se ve que escucha) con su nombre
// como producto y sin version.
type NativeComponentBuilder struct {
    versionTextParser *VersionTextParser
}

func NativeComponentBuilderGetInstance() *NativeComponentBuilder {
    return &NativeComponentBuilder{versionTextParser: VersionTextParserGetInstance()}
}

// GetRuleOrNil por prefijo del nombre del ejecutable (php-fpm8.2 -> php); nil = programa desconocido (no se lanza).
func (b *NativeComponentBuilder) GetRuleOrNil(programName string) *entities.NativeProgramRuleEntity {
    programName = strings.ToLower(programName)
    for _, nativeProgramRule := range enums.NativeProgramRuleEnum {
        if strings.HasPrefix(programName, nativeProgramRule.Prefix) {
            return entities.NativeProgramRuleEntityFromPrimitives(map[string]any{
                enums.NativeProgramRuleKeyEnum.PRODUCT: nativeProgramRule.Product,
                enums.NativeProgramRuleKeyEnum.ARGS:    nativeProgramRule.Args,
            })
        }
    }
    return nil
}

// GetComponentEntity commandOutput = la salida de `<exe> <args>` (vacia si no se lanzo o fallo). mysqld que dice
// MariaDB es mariadb.
func (b *NativeComponentBuilder) GetComponentEntity(listeningProgramEntity *entities.ListeningProgramEntity, nativeProgramRuleEntity *entities.NativeProgramRuleEntity, commandOutput string) *entities.InfraComponentEntity {
    product := strings.ToLower(listeningProgramEntity.GetProgramName())
    version, versionSource := "", ""
    if nativeProgramRuleEntity != nil {
        product = nativeProgramRuleEntity.GetProduct()
        if product == enums.InfraProductEnum.MYSQL && strings.Contains(strings.ToLower(commandOutput), enums.MARIADB_OUTPUT_MARK) {
            product = enums.InfraProductEnum.MARIADB
        }
        if version = b.versionTextParser.GetVersionFromText(commandOutput); version != "" {
            versionSource = enums.VersionSourceEnum.COMMAND
        }
    }
    return entities.InfraComponentEntityFromPrimitives(map[string]any{
        enums.InfraComponentAttributeEnum.ORIGIN:         enums.InfraComponentOriginEnum.NATIVE,
        enums.InfraComponentAttributeEnum.PRODUCT:        product,
        enums.InfraComponentAttributeEnum.VERSION:        version,
        enums.InfraComponentAttributeEnum.VERSION_SOURCE: versionSource,
        enums.InfraComponentAttributeEnum.NAME:           listeningProgramEntity.GetProcessName(),
        enums.InfraComponentAttributeEnum.EXE:            listeningProgramEntity.GetExe(),
        enums.InfraComponentAttributeEnum.IS_EXPOSED:     listeningProgramEntity.IsExposed(),
        enums.InfraComponentAttributeEnum.PORTS:          listeningProgramEntity.GetPorts(),
    })
}
