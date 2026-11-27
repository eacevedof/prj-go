package services

import (
    "testing"

    "siem-backend/tests"

    "siem-backend/src/modules/cves/domain/enums"
    "siem-backend/src/modules/cves/domain/entities"
    "siem-backend/src/modules/cves/domain/services"
)

func getComponent(projectName string, agentName string, product string, isExposed bool, cves ...entities.CveSummaryPrimitives) entities.CveComponentPrimitives {
    return entities.CveComponentPrimitives{
        CveComponentBasePrimitives: entities.CveComponentBasePrimitives{ProjectName: projectName, AgentName: agentName, Product: product, IsExposed: isExposed},
        Cves:                       cves,
    }
}

func getCve(cveId string, severity string, cvssScore float64, isKev bool) entities.CveSummaryPrimitives {
    return entities.CveSummaryPrimitives{CveId: cveId, Severity: severity, CvssScore: &cvssScore, IsKev: isKev}
}

func getProducts(components []entities.CveComponentPrimitives) []string {
    products := []string{}
    for _, component := range components {
        products = append(products, component.Product)
    }
    return products
}

func TestComponentsAreSortedByWorstSeverityThenExposure(t *testing.T) {
    components := []entities.CveComponentPrimitives{
        getComponent("b", "web", "mysql", false),
        getComponent("a", "web", "redis", false, getCve("CVE-1", "medium", 5.0, false)),
        getComponent("a", "web", "nginx", true, getCve("CVE-2", "medium", 5.3, false)),
        getComponent("a", "db", "postgres", false, getCve("CVE-3", "low", 2.0, true)),
        getComponent("a", "web", "php", false, getCve("CVE-4", "high", 7.5, false), getCve("CVE-5", "critical", 9.8, false)),
    }
    services.CveComponentsSorterGetInstance().SortComponents(components)
    // postgres: un KEV cuenta como critical, y empata con php (critical) -> decide el proyecto/agente (db < web)
    tests.AssertEquals(t, []string{"postgres", "php", "nginx", "redis", "mysql"}, getProducts(components))
    tests.AssertEquals(t, "CVE-5", components[1].Cves[0].CveId)
}

func TestCvesOfAComponentPutKevFirst(t *testing.T) {
    cves := []entities.CveSummaryPrimitives{
        getCve("CVE-A", "critical", 9.8, false),
        getCve("CVE-B", "medium", 5.0, true),
        getCve("CVE-C", "high", 7.5, false),
    }
    services.CveComponentsSorterGetInstance().SortCves(cves)
    tests.AssertEquals(t, []string{"CVE-B", "CVE-A", "CVE-C"}, []string{cves[0].CveId, cves[1].CveId, cves[2].CveId})
}

func TestProductSourcesMapTheAgentProductNames(t *testing.T) {
    tests.AssertEquals(t, "postgresql", enums.CveProductSourceEnum["postgres"].OsvPackage)
    tests.AssertEquals(t, "golang", enums.CveProductSourceEnum["go"].OsvPackage)
    tests.AssertEquals(t, "apache-http-server", enums.CveProductSourceEnum["apache"].EndOfLifeSlug)
    _, isSupported := enums.CveProductSourceEnum["linux"]
    tests.AssertEquals(t, false, isSupported)
}

func TestSourceUrlIsNvdForCvesAndOsvOtherwise(t *testing.T) {
    cveSourceUrlBuilder := services.CveSourceUrlBuilderGetInstance()
    tests.AssertEquals(t, "https://nvd.nist.gov/vuln/detail/CVE-2024-31449", cveSourceUrlBuilder.GetSourceUrl("CVE-2024-31449", "BIT-redis-2024-31449"))
    tests.AssertEquals(t, "https://osv.dev/vulnerability/GHSA-abcd", cveSourceUrlBuilder.GetSourceUrl("GHSA-abcd", "GHSA-abcd"))
}

func TestEndOfLifeStatus(t *testing.T) {
    endOfLifeResolver := services.EndOfLifeResolverGetInstance()
    tests.AssertEquals(t, []string{"8.2", "8"}, endOfLifeResolver.GetCycles("8.2.10"))
    tests.AssertEquals(t, []string{"16"}, endOfLifeResolver.GetCycles("16"))

    expired := endOfLifeResolver.GetStatus(map[string]any{"eol": "2024-11-25", "latest": "8.1.31"}, "2026-11-27")
    tests.AssertEquals(t, true, *expired.IsEol)
    tests.AssertEquals(t, "2024-11-25", expired.EolDate)
    tests.AssertEquals(t, "8.1.31", expired.LatestVersion)

    supported := endOfLifeResolver.GetStatus(map[string]any{"eol": false, "latest": "7.4.12"}, "2026-11-27")
    tests.AssertEquals(t, false, *supported.IsEol)

    unknown := endOfLifeResolver.GetStatus(map[string]any{}, "2026-11-27")
    tests.AssertNil(t, toAny(unknown.IsEol))
}

// toAny un puntero nil tipado no es nil como any: AssertNil necesita el nil de verdad.
func toAny(isEol *bool) any {
    if isEol == nil {
        return nil
    }
    return isEol
}
