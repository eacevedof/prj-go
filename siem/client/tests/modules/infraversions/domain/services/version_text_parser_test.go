package services

import (
    "testing"

    "siem-client/src/modules/infraversions/domain/services"
    "siem-client/tests"
)

func TestVersionFromCommandOutputs(t *testing.T) {
    versionTextParser := services.VersionTextParserGetInstance()
    outputs := map[string]string{
        "nginx version: nginx/1.24.0 (Ubuntu)":                                   "1.24.0",
        "PHP 8.2.7 (fpm-fcgi) (built: Jun  9 2023 19:37:27)":                     "8.2.7",
        "Python 3.11.2":                                                          "3.11.2",
        "Redis server v=7.2.4 sha=00000000:0 malloc=jemalloc-5.3.0 bits=64":      "7.2.4",
        "OpenSSH_9.2p1 Debian-2+deb12u3, OpenSSL 3.0.15 3 Sep 2024":              "9.2p1",
        "mariadbd  Ver 10.11.6-MariaDB-0+deb12u1 for debian-linux-gnu on x86_64": "10.11.6",
        "Server version: Apache/2.4.57 (Debian)":                                 "2.4.57",
        "Version:      3.1.2\nCodename:     comte":                               "3.1.2",
        `openjdk version "21.0.2" 2024-01-16`:                                    "21.0.2",
        "jdk-21.0.2+13":                                                          "21.0.2",
        "command not found":                                                      "",
    }
    for output, expected := range outputs {
        tests.AssertEquals(t, expected, versionTextParser.GetVersionFromText(output), output)
    }
}

func TestVersionFromImageTag(t *testing.T) {
    versionTextParser := services.VersionTextParserGetInstance()
    tags := map[string]string{"v3.1.2": "3.1.2", "11.4": "11.4", "16": "16", "1.27-alpine": "1.27", "latest": "", "alpine": "", "": ""}
    for tag, expected := range tags {
        tests.AssertEquals(t, expected, versionTextParser.GetVersionFromTag(tag), tag)
    }
}
