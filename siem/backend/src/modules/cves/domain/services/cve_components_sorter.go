package services

import (
    "cmp"
    "slices"
    "strings"

    "siem-backend/src/modules/cves/domain/enums"
    "siem-backend/src/modules/cves/domain/entities"
)

// CveComponentsSorter el orden de la pantalla CVE: primero lo mas urgente.
//   - componentes: peor gravedad de sus vulnerabilidades, luego los que se ven desde fuera, y despues proyecto, agente
//     y producto (A-Z sin distinguir mayusculas).
//   - vulnerabilidades de un componente: las que ya se explotan (KEV), luego CVSS y EPSS de mayor a menor.
type CveComponentsSorter struct{}

func CveComponentsSorterGetInstance() *CveComponentsSorter {
    return &CveComponentsSorter{}
}

func (s *CveComponentsSorter) SortComponents(components []entities.CveComponentPrimitives) {
    for index := range components {
        s.SortCves(components[index].Cves)
    }
    slices.SortStableFunc(components, func(left entities.CveComponentPrimitives, right entities.CveComponentPrimitives) int {
        if worstSeverityComparison := cmp.Compare(s.GetWorstSeverityRank(right.Cves), s.GetWorstSeverityRank(left.Cves)); worstSeverityComparison != 0 {
            return worstSeverityComparison
        }
        if left.IsExposed != right.IsExposed {
            if left.IsExposed {
                return -1
            }
            return 1
        }
        return cmp.Or(
            cmp.Compare(strings.ToLower(left.ProjectName), strings.ToLower(right.ProjectName)),
            cmp.Compare(strings.ToLower(left.AgentName), strings.ToLower(right.AgentName)),
            cmp.Compare(strings.ToLower(left.Product), strings.ToLower(right.Product)),
            cmp.Compare(left.Name, right.Name),
        )
    })
}

func (s *CveComponentsSorter) SortCves(cves []entities.CveSummaryPrimitives) {
    slices.SortStableFunc(cves, func(left entities.CveSummaryPrimitives, right entities.CveSummaryPrimitives) int {
        if left.IsKev != right.IsKev {
            if left.IsKev {
                return -1
            }
            return 1
        }
        return cmp.Or(
            cmp.Compare(s.getScore(right.CvssScore), s.getScore(left.CvssScore)),
            cmp.Compare(enums.CveSeverityEnum.RANKS[right.Severity], enums.CveSeverityEnum.RANKS[left.Severity]),
            cmp.Compare(s.getScore(right.Epss), s.getScore(left.Epss)),
            cmp.Compare(left.CveId, right.CveId),
        )
    })
}

// GetWorstSeverityRank el rango (CveSeverityEnum.RANKS) de la peor; un KEV cuenta como critical. Sin ninguna, NO_RANK.
func (s *CveComponentsSorter) GetWorstSeverityRank(cves []entities.CveSummaryPrimitives) int {
    worstRank := enums.CveSeverityEnum.NO_RANK
    for _, cve := range cves {
        rank := enums.CveSeverityEnum.RANKS[cve.Severity]
        if cve.IsKev {
            rank = enums.CveSeverityEnum.RANKS[enums.CveSeverityEnum.CRITICAL]
        }
        worstRank = max(worstRank, rank)
    }
    return worstRank
}

func (s *CveComponentsSorter) getScore(score *float64) float64 {
    if score == nil {
        return enums.CveSeverityEnum.NO_SCORE
    }
    return *score
}
