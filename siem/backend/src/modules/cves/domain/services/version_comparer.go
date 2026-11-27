package services

import (
    "regexp"
    "strconv"
    "strings"

    "siem-backend/src/modules/cves/domain/enums"
)

var versionNumbersPattern = regexp.MustCompile(`\d+`)

// VersionComparer compara versiones de producto por sus numeros (1.27.2 < 1.27.10; 8.4.13.1 > 8.4.13). Lo que vaya
// tras un guion (1.27.2-debian-12-r3, 16.2-1.pgdg) no cuenta: OSV Bitnami usa versiones upstream. "0" y "" son el
// principio de todo (el introduced "0" de OSV).
type VersionComparer struct{}

func VersionComparerGetInstance() *VersionComparer {
    return &VersionComparer{}
}

// GetComparison -1 si left < right, 0 si son iguales, 1 si left > right.
func (c *VersionComparer) GetComparison(left string, right string) int {
    leftNumbers := c.getNumbers(left)
    rightNumbers := c.getNumbers(right)
    for index := 0; index < max(len(leftNumbers), len(rightNumbers)); index++ {
        leftNumber, rightNumber := 0, 0
        if index < len(leftNumbers) {
            leftNumber = leftNumbers[index]
        }
        if index < len(rightNumbers) {
            rightNumber = rightNumbers[index]
        }
        if leftNumber != rightNumber {
            if leftNumber < rightNumber {
                return -1
            }
            return 1
        }
    }
    return 0
}

// GetUpstreamVersion la version sin la v delante ni lo del empaquetado: v1.27.2-debian-12-r3 -> 1.27.2.
func (c *VersionComparer) GetUpstreamVersion(version string) string {
    upstreamVersion, _, _ := strings.Cut(
        strings.TrimPrefix(strings.TrimSpace(version), enums.VersionFormatEnum.PREFIX), enums.VersionFormatEnum.PACKAGE_SEPARATOR,
    )
    return upstreamVersion
}

func (c *VersionComparer) getNumbers(version string) []int {
    numbers := []int{}
    for _, rawNumber := range versionNumbersPattern.FindAllString(c.GetUpstreamVersion(version), -1) {
        number, err := strconv.Atoi(rawNumber)
        if err != nil {
            number = 0
        }
        numbers = append(numbers, number)
    }
    return numbers
}
