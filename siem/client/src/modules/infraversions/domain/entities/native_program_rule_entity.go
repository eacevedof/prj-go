package entities

import (
    "slices"
    "strings"

    sharedservices "siem-client/src/modules/shared/domain/services"

    "siem-client/src/modules/infraversions/domain/enums"
)

// NativeProgramRuleEntity el producto de un programa conocido del host (una fila de NativeProgramRuleEnum) y los
// argumentos con los que se le pide la version.
type NativeProgramRuleEntity struct {
    product string
    args    []string
}

// NativeProgramRuleEntityFromPrimitives claves de NativeProgramRuleKeyEnum (args como []string).
func NativeProgramRuleEntityFromPrimitives(primitives map[string]any) *NativeProgramRuleEntity {
    rawArgs, _ := primitives[enums.NativeProgramRuleKeyEnum.ARGS].([]string)
    args := []string{}
    for _, arg := range rawArgs {
        if arg = strings.TrimSpace(arg); arg != "" {
            args = append(args, arg)
        }
    }
    return &NativeProgramRuleEntity{
        product: strings.ToLower(sharedservices.GetTrimmedString(primitives, enums.NativeProgramRuleKeyEnum.PRODUCT)),
        args:    args,
    }
}

func (e *NativeProgramRuleEntity) GetProduct() string {
    return e.product
}

func (e *NativeProgramRuleEntity) GetArgs() []string {
    return slices.Clone(e.args)
}
