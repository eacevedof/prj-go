package services

import (
    "math"
    "strings"

    "siem-backend/src/modules/cves/domain/enums"
)

// CvssScoreCalculator la puntuacion base (0-10) de un vector CVSS v3.x ("CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"),
// con la formula de la especificacion 3.1 (vale para 3.0: solo cambia el redondeo en casos limite). OSV da el vector,
// no la nota.
type CvssScoreCalculator struct {
    requiredBaseMetricsNames []string
}

func CvssScoreCalculatorGetInstance() *CvssScoreCalculator {
    return &CvssScoreCalculator{
        requiredBaseMetricsNames: []string{
            enums.CvssMetricEnum.ATTACK_VECTOR, enums.CvssMetricEnum.ATTACK_COMPLEXITY, enums.CvssMetricEnum.PRIVILEGES_REQUIRED,
            enums.CvssMetricEnum.USER_INTERACTION, enums.CvssMetricEnum.SCOPE, enums.CvssMetricEnum.CONFIDENTIALITY,
            enums.CvssMetricEnum.INTEGRITY, enums.CvssMetricEnum.AVAILABILITY,
        },
    }
}

// GetBaseScore false si no es un vector v3.x completo y valido (un CVSS v4 o v2 no se calcula aqui).
func (c *CvssScoreCalculator) GetBaseScore(vector string) (float64, bool) {
    metrics, isV3 := c.getMetrics(vector)
    if !isV3 {
        return 0, false
    }
    for _, metricName := range c.requiredBaseMetricsNames {
        if metrics[metricName] == "" {
            return 0, false
        }
    }

    isScopeChanged := metrics[enums.CvssMetricEnum.SCOPE] == enums.CvssMetricEnum.SCOPE_CHANGED
    privilegesWeights := enums.CvssWeightEnum.PRIVILEGES_UNCHANGED
    if isScopeChanged {
        privilegesWeights = enums.CvssWeightEnum.PRIVILEGES_CHANGED
    }
    attackVector, isAttackVectorOk := enums.CvssWeightEnum.ATTACK_VECTOR[metrics[enums.CvssMetricEnum.ATTACK_VECTOR]]
    attackComplexity, isAttackComplexityOk := enums.CvssWeightEnum.ATTACK_COMPLEXITY[metrics[enums.CvssMetricEnum.ATTACK_COMPLEXITY]]
    privileges, isPrivilegesOk := privilegesWeights[metrics[enums.CvssMetricEnum.PRIVILEGES_REQUIRED]]
    userInteraction, isUserInteractionOk := enums.CvssWeightEnum.USER_INTERACTION[metrics[enums.CvssMetricEnum.USER_INTERACTION]]
    confidentiality, isConfidentialityOk := enums.CvssWeightEnum.IMPACT[metrics[enums.CvssMetricEnum.CONFIDENTIALITY]]
    integrity, isIntegrityOk := enums.CvssWeightEnum.IMPACT[metrics[enums.CvssMetricEnum.INTEGRITY]]
    availability, isAvailabilityOk := enums.CvssWeightEnum.IMPACT[metrics[enums.CvssMetricEnum.AVAILABILITY]]
    if !isAttackVectorOk || !isAttackComplexityOk || !isPrivilegesOk || !isUserInteractionOk || !isConfidentialityOk ||
        !isIntegrityOk || !isAvailabilityOk || (metrics[enums.CvssMetricEnum.SCOPE] != enums.CvssMetricEnum.SCOPE_UNCHANGED && !isScopeChanged) {
        return 0, false
    }

    impactSubScore := 1 - (1-confidentiality)*(1-integrity)*(1-availability)
    impact := enums.CvssWeightEnum.IMPACT_UNCHANGED_FACTOR * impactSubScore
    if isScopeChanged {
        impact = enums.CvssWeightEnum.IMPACT_CHANGED_FACTOR*(impactSubScore-enums.CvssWeightEnum.IMPACT_CHANGED_OFFSET) -
            enums.CvssWeightEnum.IMPACT_CHANGED_POWER_FACTOR*math.Pow(
                impactSubScore-enums.CvssWeightEnum.IMPACT_CHANGED_POWER_OFFSET, enums.CvssWeightEnum.IMPACT_CHANGED_EXPONENT,
            )
    }
    exploitability := enums.CvssWeightEnum.EXPLOITABILITY_FACTOR * attackVector * attackComplexity * privileges * userInteraction
    if impact <= 0 {
        return 0, true
    }
    if isScopeChanged {
        return c.getRoundedUp(math.Min(enums.CvssWeightEnum.SCOPE_CHANGED_FACTOR*(impact+exploitability), enums.CvssWeightEnum.MAX_SCORE)), true
    }
    return c.getRoundedUp(math.Min(impact+exploitability, enums.CvssWeightEnum.MAX_SCORE)), true
}

func (c *CvssScoreCalculator) getMetrics(vector string) (map[string]string, bool) {
    parts := strings.Split(strings.TrimSpace(vector), enums.CvssMetricEnum.PART_SEPARATOR)
    if len(parts) < 2 || !strings.HasPrefix(parts[0], enums.CvssMetricEnum.VECTOR_V3_PREFIX) {
        return nil, false
    }
    metrics := map[string]string{}
    for _, part := range parts[1:] {
        if name, value, isPair := strings.Cut(part, enums.CvssMetricEnum.VALUE_SEPARATOR); isPair {
            metrics[name] = value
        }
    }
    return metrics, true
}

// getRoundedUp el Roundup de la especificacion 3.1 (apendice A): el menor numero con un decimal >= x, sin errores de
// coma flotante.
func (c *CvssScoreCalculator) getRoundedUp(value float64) float64 {
    integerInput := int64(math.Round(value * enums.CvssWeightEnum.ROUND_UP_SCALE))
    if integerInput%enums.CvssWeightEnum.ROUND_UP_STEP == 0 {
        return float64(integerInput) / enums.CvssWeightEnum.ROUND_UP_SCALE
    }
    return (math.Floor(float64(integerInput)/float64(enums.CvssWeightEnum.ROUND_UP_STEP)) + 1) / enums.CvssWeightEnum.ROUND_UP_DECIMALS
}
