package services

import (
    "net/url"
    "strings"

    "siem-backend/src/modules/cves/domain/enums"
)

// CveSourceUrlBuilder el enlace a la fuente original: la ficha de NVD si es un CVE; si no (GHSA, BIT-...), la de OSV.
type CveSourceUrlBuilder struct{}

func CveSourceUrlBuilderGetInstance() *CveSourceUrlBuilder {
    return &CveSourceUrlBuilder{}
}

func (b *CveSourceUrlBuilder) GetSourceUrl(cveId string, osvId string) string {
    if strings.HasPrefix(cveId, enums.CveIdEnum.PREFIX) {
        return enums.CveSourceEnum.NVD_DETAIL_URL + url.PathEscape(cveId)
    }
    return b.GetOsvUrl(osvId)
}

func (b *CveSourceUrlBuilder) GetOsvUrl(osvId string) string {
    return enums.CveSourceEnum.OSV_DETAIL_URL + url.PathEscape(osvId)
}
