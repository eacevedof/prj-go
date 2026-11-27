package services

import (
    "testing"

    "siem-backend/tests"

    "siem-backend/src/modules/cves/domain/enums"
    "siem-backend/src/modules/cves/domain/services"
)

func TestCvssV31BaseScoreOfKnownVectors(t *testing.T) {
    cvssScoreCalculator := services.CvssScoreCalculatorGetInstance()
    for vector, expectedScore := range map[string]float64{
        // log4shell
        "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:C/C:H/I:H/A:H": 10.0,
        "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H": 9.8,
        "CVSS:3.1/AV:N/AC:H/PR:N/UI:N/S:U/C:H/I:N/A:N": 5.9,
        "CVSS:3.1/AV:N/AC:L/PR:N/UI:R/S:C/C:L/I:L/A:N": 6.1,
        "CVSS:3.0/AV:L/AC:L/PR:L/UI:N/S:U/C:H/I:H/A:H": 7.8,
        "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:N/I:N/A:N": 0,
    } {
        score, isScored := cvssScoreCalculator.GetBaseScore(vector)
        tests.AssertEquals(t, true, isScored, vector)
        tests.AssertEquals(t, expectedScore, score, vector)
    }
}

func TestCvssWithoutAV3VectorIsNotScored(t *testing.T) {
    cvssScoreCalculator := services.CvssScoreCalculatorGetInstance()
    for _, vector := range []string{"", "CVSS:4.0/AV:N/AC:L/AT:N/PR:N/UI:N/VC:H/VI:H/VA:H/SC:N/SI:N/SA:N", "CVSS:3.1/AV:N/AC:L", "AV:N/AC:L/Au:N/C:P/I:P/A:P"} {
        _, isScored := cvssScoreCalculator.GetBaseScore(vector)
        tests.AssertEquals(t, false, isScored, vector)
    }
}

func TestSeverityComesFromScoreOrFromOsv(t *testing.T) {
    osvVulnerabilityParser := services.OsvVulnerabilityParserGetInstance()
    score := func(value float64) *float64 { return &value }
    tests.AssertEquals(t, enums.CveSeverityEnum.CRITICAL, osvVulnerabilityParser.GetSeverity(score(9.8), "LOW"))
    tests.AssertEquals(t, enums.CveSeverityEnum.HIGH, osvVulnerabilityParser.GetSeverity(score(7.0), ""))
    tests.AssertEquals(t, enums.CveSeverityEnum.MEDIUM, osvVulnerabilityParser.GetSeverity(score(5.9), ""))
    tests.AssertEquals(t, enums.CveSeverityEnum.LOW, osvVulnerabilityParser.GetSeverity(score(3.1), ""))
    tests.AssertEquals(t, enums.CveSeverityEnum.MEDIUM, osvVulnerabilityParser.GetSeverity(nil, "Moderate"))
    tests.AssertEquals(t, enums.CveSeverityEnum.HIGH, osvVulnerabilityParser.GetSeverity(nil, "high"))
    tests.AssertEquals(t, enums.CveSeverityEnum.UNKNOWN, osvVulnerabilityParser.GetSeverity(nil, ""))
}
