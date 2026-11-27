package services

import (
    "testing"

    "siem-client/src/modules/infraversions/domain/entities"
    "siem-client/src/modules/infraversions/domain/services"
    "siem-client/tests"
)

func getInspect(name string, image string, env []any, labels map[string]any, ports map[string]any, networkMode string, isRunning bool) map[string]any {
    return map[string]any{
        "Name":            "/" + name,
        "State":           map[string]any{"Running": isRunning},
        "Config":          map[string]any{"Image": image, "Env": env, "Labels": labels},
        "HostConfig":      map[string]any{"NetworkMode": networkMode},
        "NetworkSettings": map[string]any{"Ports": ports},
    }
}

func getProductVersions(componentEntities []*entities.InfraComponentEntity) []string {
    productVersions := []string{}
    for _, componentEntity := range componentEntities {
        productVersions = append(productVersions, componentEntity.GetProduct()+" "+componentEntity.GetVersion()+" "+componentEntity.GetVersionSource())
    }
    return productVersions
}

func TestOfficialImageVersionComesFromItsEnv(t *testing.T) {
    componentEntities := services.DockerComponentsBuilderGetInstance().GetComponentEntities(getInspect(
        "cont-mariadb", "mariadb:11.4",
        []any{"PATH=/usr/bin", "MARIADB_VERSION=1:11.4.3+maria~ubu2404", "GOSU_VERSION=1.17"},
        nil,
        map[string]any{"3306/tcp": []any{map[string]any{"HostIp": "127.0.0.1", "HostPort": "3306"}}},
        "bridge", true,
    ))
    tests.AssertEquals(t, []string{"mariadb 11.4.3 env:MARIADB_VERSION"}, getProductVersions(componentEntities))
    tests.AssertEquals(t, false, componentEntities[0].IsExposed())
    tests.AssertEquals(t, []string{"127.0.0.1:3306->3306/tcp"}, componentEntities[0].GetPorts())
    tests.AssertEquals(t, "docker|cont-mariadb|mariadb", componentEntities[0].GetKey())
}

func TestTraefikVersionComesFromTheOciLabelAndIsExposed(t *testing.T) {
    componentEntities := services.DockerComponentsBuilderGetInstance().GetComponentEntities(getInspect(
        "dokploy-traefik", "traefik:v3.1",
        []any{"PATH=/usr/bin"},
        map[string]any{"org.opencontainers.image.version": "v3.1.2"},
        map[string]any{
            "443/tcp": []any{map[string]any{"HostIp": "", "HostPort": "443"}},
            "80/tcp":  []any{map[string]any{"HostIp": "0.0.0.0", "HostPort": "80"}},
        },
        "bridge", true,
    ))
    tests.AssertEquals(t, []string{"traefik 3.1.2 label"}, getProductVersions(componentEntities))
    tests.AssertEquals(t, true, componentEntities[0].IsExposed())
    tests.AssertEquals(t, []string{"0.0.0.0:443->443/tcp", "0.0.0.0:80->80/tcp"}, componentEntities[0].GetPorts())
}

func TestCustomImageKeepsInheritedRuntimesButNotItsOwnName(t *testing.T) {
    componentEntities := services.DockerComponentsBuilderGetInstance().GetComponentEntities(getInspect(
        "eduardoaf-web", "registry.local:5000/eduardoaf/web:latest",
        []any{"PHP_VERSION=8.3.14", "NGINX_VERSION=1.27.2"},
        nil, nil, "bridge", true,
    ))
    tests.AssertEquals(t, []string{"php 8.3.14 env:PHP_VERSION", "nginx 1.27.2 env:NGINX_VERSION"}, getProductVersions(componentEntities))
}

func TestUnknownImageWithoutEnvShowsUpWithItsTag(t *testing.T) {
    componentEntities := services.DockerComponentsBuilderGetInstance().GetComponentEntities(getInspect(
        "n8n", "docker.n8n.io/n8nio/n8n:1.70.3", []any{}, nil, nil, "host", true,
    ))
    tests.AssertEquals(t, []string{"n8n 1.70.3 tag"}, getProductVersions(componentEntities))
    tests.AssertEquals(t, true, componentEntities[0].IsExposed())
    tests.AssertEquals(t, []string{"host-network"}, componentEntities[0].GetPorts())
}

func TestStoppedContainerIsNotInventoried(t *testing.T) {
    componentEntities := services.DockerComponentsBuilderGetInstance().GetComponentEntities(getInspect(
        "old-redis", "redis:7", []any{"REDIS_VERSION=7.2.4"}, nil, nil, "bridge", false,
    ))
    tests.AssertEquals(t, 0, len(componentEntities))
}

func TestMssqlUsesItsOwnLabelAndNotTheUbuntuBase(t *testing.T) {
    componentEntities := services.DockerComponentsBuilderGetInstance().GetComponentEntities(getInspect(
        "sql", "mcr.microsoft.com/mssql/server:2022-latest", []any{},
        map[string]any{"com.microsoft.version": "16.0.4325.4", "org.opencontainers.image.version": "22.04"},
        nil, "bridge", true,
    ))
    tests.AssertEquals(t, []string{"mssql 16.0.4325.4 label"}, getProductVersions(componentEntities))
}

func TestUnknownImagePrefersItsTagOverAnInheritedOciLabel(t *testing.T) {
    componentEntities := services.DockerComponentsBuilderGetInstance().GetComponentEntities(getInspect(
        "app", "localhost/acme/app:2.4.1", []any{}, map[string]any{"org.opencontainers.image.version": "22.04"}, nil, "bridge", true,
    ))
    tests.AssertEquals(t, []string{"app 2.4.1 tag"}, getProductVersions(componentEntities))
}

func TestIpv6BindingIsWrittenWithBrackets(t *testing.T) {
    componentEntities := services.DockerComponentsBuilderGetInstance().GetComponentEntities(getInspect(
        "web", "nginx:1.27", []any{"NGINX_VERSION=1.27.2"}, nil,
        map[string]any{"80/tcp": []any{map[string]any{"HostIp": "::", "HostPort": "8080"}, map[string]any{"HostIp": "::1", "HostPort": "8081"}}},
        "bridge", true,
    ))
    tests.AssertEquals(t, []string{"[::1]:8081->80/tcp", "[::]:8080->80/tcp"}, componentEntities[0].GetPorts())
    tests.AssertEquals(t, true, componentEntities[0].IsExposed())
}
