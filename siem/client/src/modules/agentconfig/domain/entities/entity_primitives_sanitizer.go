package entities

import "strings"

// EntityPrimitivesSanitizer lo que hacen todas las entidades de la config al construirse desde primitivos
// (siem-client.json o la config remota): trim de cada texto y el valor por defecto de lo que no viene.
type EntityPrimitivesSanitizer struct{}

func EntityPrimitivesSanitizerGetInstance() *EntityPrimitivesSanitizer {
    return &EntityPrimitivesSanitizer{}
}

// GetIntOrDefault en siem-client.json un 0 (o la clave ausente) = el valor por defecto.
func (s *EntityPrimitivesSanitizer) GetIntOrDefault(value int, defaultValue int) int {
    if value == 0 {
        return defaultValue
    }
    return value
}

func (s *EntityPrimitivesSanitizer) GetStringOrDefault(value string, defaultValue string) string {
    if trimmedValue := s.GetTrimmed(value); trimmedValue != "" {
        return trimmedValue
    }
    return defaultValue
}

func (s *EntityPrimitivesSanitizer) GetTrimmed(value string) string {
    return strings.TrimSpace(value)
}

// GetBoolOrTrue un is_*_enabled ausente (nil) = true.
func (s *EntityPrimitivesSanitizer) GetBoolOrTrue(value *bool) bool {
    return value == nil || *value
}

// GetTrimmedStrings sin los vacios.
func (s *EntityPrimitivesSanitizer) GetTrimmedStrings(values []string) []string {
    trimmedValues := []string{}
    for _, value := range values {
        if trimmedValue := s.GetTrimmed(value); trimmedValue != "" {
            trimmedValues = append(trimmedValues, trimmedValue)
        }
    }
    return trimmedValues
}
