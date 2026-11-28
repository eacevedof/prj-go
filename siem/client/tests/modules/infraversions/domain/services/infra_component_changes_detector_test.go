package services

import (
    "encoding/json"
    "testing"
    "time"

    agentconfigentities "siem-client/src/modules/agentconfig/domain/entities"

    "siem-client/src/modules/infraversions/domain/entities"
    "siem-client/src/modules/infraversions/domain/services"
    "siem-client/tests"
)

func getComponentEntity(name string, product string, version string, isExposed bool) *entities.InfraComponentEntity {
    return entities.InfraComponentEntityFromPrimitives(map[string]any{
        "origin": "docker", "product": product, "version": version, "version_source": "tag", "name": name,
        "image": product + ":" + version, "is_exposed": isExposed, "ports": []string{"0.0.0.0:80->80/tcp"},
    })
}

// throughJson el estado se guarda y se relee como JSON: los []string vuelven como []any.
func throughJson(t *testing.T, components map[string]any) map[string]any {
    t.Helper()
    rawComponents, err := json.Marshal(components)
    tests.AssertNil(t, err)
    decodedComponents := map[string]any{}
    tests.AssertNil(t, json.Unmarshal(rawComponents, &decodedComponents))
    return decodedComponents
}

func getActions(changeEntities []*entities.InfraComponentChangeEntity) []string {
    actions := []string{}
    for _, changeEntity := range changeEntities {
        actions = append(actions, changeEntity.GetAction()+" "+changeEntity.GetInfraComponentEntity().GetProduct())
    }
    return actions
}

func TestFirstPassDetectsEverythingAsInitial(t *testing.T) {
    changeEntities, nextComponents := services.InfraComponentChangesDetectorGetInstance().GetChangesAndNextComponents(
        nil, []*entities.InfraComponentEntity{getComponentEntity("web", "nginx", "1.27.1", true)},
    )
    tests.AssertEquals(t, []string{"detected nginx"}, getActions(changeEntities))
    tests.AssertEquals(t, true, changeEntities[0].IsInitial())
    tests.AssertEquals(t, 1, len(nextComponents))
}

func TestChangesBetweenPasses(t *testing.T) {
    infraComponentChangesDetector := services.InfraComponentChangesDetectorGetInstance()
    _, previousComponents := infraComponentChangesDetector.GetChangesAndNextComponents(nil, []*entities.InfraComponentEntity{
        getComponentEntity("web", "nginx", "1.27.1", true),
        getComponentEntity("db", "mariadb", "11.4.2", false),
        getComponentEntity("cache", "redis", "7.2.4", false),
        getComponentEntity("old", "memcached", "1.6.21", false),
    })

    changeEntities, nextComponents := infraComponentChangesDetector.GetChangesAndNextComponents(throughJson(t, previousComponents), []*entities.InfraComponentEntity{
        getComponentEntity("web", "nginx", "1.27.2", true),
        getComponentEntity("db", "mariadb", "11.4.2", true),
        getComponentEntity("cache", "redis", "", false),
        getComponentEntity("new", "traefik", "3.1.2", true),
    })

    tests.AssertEquals(t, []string{"changed nginx", "changed mariadb", "detected traefik", "removed memcached"}, getActions(changeEntities))
    tests.AssertEquals(t, "1.27.1", changeEntities[0].GetPreviousVersion())
    tests.AssertEquals(t, false, changeEntities[1].WasExposed())
    tests.AssertEquals(t, false, changeEntities[2].IsInitial())
    // la version de redis no se ha podido leer: se queda la conocida y no cuenta como cambio
    redisPrimitives, _ := nextComponents["docker|cache|redis"].(map[string]any)
    tests.AssertEquals(t, "7.2.4", redisPrimitives["version"])
}

func TestFullRefreshSendsUnchangedAsPresent(t *testing.T) {
    infraComponentChangesDetector := services.InfraComponentChangesDetectorGetInstance()
    currentEntities := []*entities.InfraComponentEntity{getComponentEntity("web", "nginx", "1.27.2", true)}
    _, previousComponents := infraComponentChangesDetector.GetChangesAndNextComponents(nil, currentEntities)

    changeEntities, _ := infraComponentChangesDetector.GetChangesAndNextComponents(throughJson(t, previousComponents), currentEntities)
    tests.AssertEquals(t, 0, len(changeEntities))

    changeEntities, _ = infraComponentChangesDetector.GetFullRefreshChangesAndNextComponents(throughJson(t, previousComponents), currentEntities)
    tests.AssertEquals(t, []string{"present nginx"}, getActions(changeEntities))
}

func TestChangeEventCarriesPreviousVersionAndExposure(t *testing.T) {
    remoteMonitorEntity := agentconfigentities.RemoteMonitorEntityFromPrimitives(map[string]any{
        "monitor_uuid": "mon-infra", "monitor_type": "infra_versions", "monitor_name": "versiones",
    })
    changeEntity := entities.InfraComponentChangeEntityFromPrimitives(map[string]any{
        "action": "changed", "component": getComponentEntity("web", "nginx", "1.27.2", true).ToPrimitives(),
        "previous_version": "1.27.1", "previous_is_exposed": false,
    })
    infraComponentEvent := services.InfraComponentEventBuilderGetInstance().GetChangeEvent(remoteMonitorEntity, changeEntity, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))

    tests.AssertEquals(t, "infra_component", infraComponentEvent["event_type"])
    tests.AssertEquals(t, "nginx", infraComponentEvent["source_name"])
    tests.AssertEquals(t, "changed nginx 1.27.1 -> 1.27.2 · docker web (nginx:1.27.2) · exposed 0.0.0.0:80->80/tcp", infraComponentEvent["message"])
    attributes, _ := infraComponentEvent["attributes"].(map[string]any)
    tests.AssertEquals(t, "1.27.1", attributes["previous_version"])
    tests.AssertEquals(t, false, attributes["previous_is_exposed"])
    tests.AssertEquals(t, true, attributes["is_exposed"])
    tests.AssertEquals(t, "mon-infra", attributes["monitor_uuid"])
}
