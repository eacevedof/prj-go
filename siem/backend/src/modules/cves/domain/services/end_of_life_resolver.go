package services

import (
    "strings"

    "siem-backend/src/modules/cves/domain/enums"
    "siem-backend/src/modules/cves/domain/entities"
)

// EndOfLifeResolver la respuesta de endoflife.date para un ciclo (GET /api/<producto>/<ciclo>.json, ya decodificada):
// eol es una fecha ("2025-06-01": sin soporte desde ese dia) o un booleano (true = ya sin soporte, false = con soporte
// sin fecha). today en "YYYY-MM-DD".
type EndOfLifeResolver struct {
    versionComparer *VersionComparer
}

func EndOfLifeResolverGetInstance() *EndOfLifeResolver {
    return &EndOfLifeResolver{versionComparer: VersionComparerGetInstance()}
}

func (r *EndOfLifeResolver) GetStatus(cycle map[string]any, today string) entities.EndOfLifeStatusPrimitives {
    status := entities.EndOfLifeStatusPrimitives{}
    if latest, isString := cycle[enums.CveSourceKeyEnum.LATEST].(string); isString {
        status.LatestVersion = strings.TrimSpace(latest)
    }
    switch eol := cycle[enums.CveSourceKeyEnum.EOL].(type) {
    case bool:
        isEol := eol
        status.IsEol = &isEol
    case string:
        eolDate := strings.TrimSpace(eol)
        if eolDate == "" {
            return status
        }
        isEol := eolDate <= today
        status.IsEol = &isEol
        status.EolDate = eolDate
    }
    return status
}

// GetCycles los ciclos por los que preguntar, del mas concreto al mas general: 8.2.10 -> 8.2, 8.
func (r *EndOfLifeResolver) GetCycles(version string) []string {
    parts := strings.Split(r.versionComparer.GetUpstreamVersion(version), enums.VersionFormatEnum.PART_SEPARATOR)
    if len(parts) == 0 || parts[0] == "" {
        return []string{}
    }
    if len(parts) == 1 {
        return []string{parts[0]}
    }
    return []string{parts[0] + enums.VersionFormatEnum.PART_SEPARATOR + parts[1], parts[0]}
}
