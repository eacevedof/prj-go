package services

import (
    "regexp"
    "strings"

    "siem-client/src/modules/infraversions/domain/enums"
)

// VersionTextParser saca el numero de version de un texto libre: la salida de `nginx -v`, el valor de PHP_VERSION, el
// tag de una imagen. Se queda con la primera secuencia con puntos (1.24.0); vacio si no hay ninguna. Las regex
// (VersionPatternEnum) se compilan una vez, en GetInstance.
type VersionTextParser struct {
    dottedVersionPattern *regexp.Regexp
    tagVersionPattern    *regexp.Regexp
}

func VersionTextParserGetInstance() *VersionTextParser {
    return &VersionTextParser{
        dottedVersionPattern: regexp.MustCompile(enums.VersionPatternEnum.DOTTED_VERSION),
        tagVersionPattern:    regexp.MustCompile(enums.VersionPatternEnum.TAG_VERSION),
    }
}

// GetVersionFromText "nginx version: nginx/1.24.0 (Ubuntu)" -> 1.24.0 · "Redis server v=7.2.4 sha=..." -> 7.2.4 ·
// "OpenSSH_9.2p1 Debian-2" -> 9.2p1. Un numero suelto ("16") no cuenta: en una salida libre es demasiado ambiguo.
func (p *VersionTextParser) GetVersionFromText(text string) string {
    return p.dottedVersionPattern.FindString(text)
}

// GetVersionFromTag el tag de una imagen (lo que va tras los dos puntos): aqui si vale un numero suelto (postgres:16).
func (p *VersionTextParser) GetVersionFromTag(tag string) string {
    matches := p.tagVersionPattern.FindStringSubmatch(strings.TrimSpace(tag))
    if len(matches) < 2 {
        return ""
    }
    return matches[1]
}
