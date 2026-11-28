package services

import (
    "path"
    "slices"
    "testing"

    "siem-client/src/modules/infraversions/domain/entities"
    "siem-client/src/modules/infraversions/domain/services"
    "siem-client/tests"
)

func getPreviousComponents(t *testing.T, componentEntities ...*entities.InfraComponentEntity) map[string]any {
    t.Helper()
    previousComponents := map[string]any{}
    for _, componentEntity := range componentEntities {
        previousComponents[componentEntity.GetKey()] = componentEntity.ToPrimitives()
    }
    return throughJson(t, previousComponents)
}

func getNativeEntity(exe string, product string, version string) *entities.InfraComponentEntity {
    return entities.InfraComponentEntityFromPrimitives(map[string]any{
        "origin": "native", "product": product, "version": version, "version_source": "command", "name": path.Base(exe),
        "exe": exe, "is_exposed": true, "ports": []string{"0.0.0.0:80/tcp"},
    })
}

func getOriginAndNames(componentEntities []*entities.InfraComponentEntity) []string {
    originAndNames := []string{}
    for _, componentEntity := range componentEntities {
        originAndNames = append(originAndNames, componentEntity.GetOrigin()+" "+componentEntity.GetName())
    }
    return originAndNames
}

func getSortedActions(changeEntities []*entities.InfraComponentChangeEntity) []string {
    actions := getActions(changeEntities)
    slices.Sort(actions)
    return actions
}

// 24: lo que depende de Docker (contenedores y motor) es regla de la entidad (IsDockerManaged).
func TestDockerManagedEntitiesAreContainersAndEngine(t *testing.T) {
    engineEntity := entities.InfraComponentEntityFromPrimitives(map[string]any{"origin": "system", "product": "docker", "name": "dockerd", "version": "27.3.1"})
    kernelEntity := entities.InfraComponentEntityFromPrimitives(map[string]any{"origin": "system", "product": "linux", "name": "kernel", "version": "6.1.0"})
    previousComponents := getPreviousComponents(t, getComponentEntity("web", "nginx", "1.27.1", true), engineEntity, kernelEntity,
        getNativeEntity("/usr/sbin/sshd", "openssh", "9.2p1"))

    dockerManagedEntities := services.PreviousInfraComponentsSelectorGetInstance().GetDockerManagedEntities(previousComponents)
    tests.AssertEquals(t, []string{"docker web", "system dockerd"}, getOriginAndNames(dockerManagedEntities))
}

// 23 / 37 / 38: un contenedor sin inspect o un programa con el cgroup ilegible siguen como en la pasada anterior, salvo
// que ya esten en el inventario de ahora.
func TestUnreadEntitiesKeepThePreviousPass(t *testing.T) {
    previousComponents := getPreviousComponents(t,
        getComponentEntity("web", "nginx", "1.27.1", true),
        getComponentEntity("db", "mariadb", "11.4.2", false),
        getComponentEntity("old", "redis", "7.2.4", false),
        getNativeEntity("/usr/sbin/sshd", "openssh", "9.2p1"),
        getNativeEntity("/usr/sbin/nginx", "nginx", "1.24.0"),
    )
    currentEntities := []*entities.InfraComponentEntity{
        getComponentEntity("db", "mariadb", "11.4.3", false),
        getNativeEntity("/usr/sbin/nginx", "nginx", "1.24.0"),
    }

    unreadEntities := services.PreviousInfraComponentsSelectorGetInstance().GetUnreadEntities(
        previousComponents, currentEntities, []string{"web", "db"}, []string{"/usr/sbin/sshd", "/usr/sbin/nginx"},
    )
    // db y nginx ya estan ahora; old no se ha dejado de leer: es una baja de verdad
    tests.AssertEquals(t, []string{"docker web", "native sshd"}, getOriginAndNames(unreadEntities))
    tests.AssertEquals(t, "1.27.1", unreadEntities[0].GetVersion())

    // el detector ya no da web ni sshd por bajas: solo old (y el cambio de version de db)
    changeEntities, _ := services.InfraComponentChangesDetectorGetInstance().GetChangesAndNextComponents(
        previousComponents, append(currentEntities, unreadEntities...),
    )
    tests.AssertEquals(t, []string{"changed mariadb", "removed redis"}, getSortedActions(changeEntities))
}

func TestFullRefreshEveryDay(t *testing.T) {
    infraFullRefreshScheduler := services.InfraFullRefreshSchedulerGetInstance()
    nowUnix := int64(1_800_000_000)

    isFullRefresh, lastFullUnix := infraFullRefreshScheduler.GetFullRefreshAndLastFullUnix(false, 0, nowUnix)
    tests.AssertEquals(t, false, isFullRefresh)
    tests.AssertEquals(t, nowUnix, lastFullUnix)

    isFullRefresh, lastFullUnix = infraFullRefreshScheduler.GetFullRefreshAndLastFullUnix(true, nowUnix-3600, nowUnix)
    tests.AssertEquals(t, false, isFullRefresh)
    tests.AssertEquals(t, nowUnix-3600, lastFullUnix)

    isFullRefresh, lastFullUnix = infraFullRefreshScheduler.GetFullRefreshAndLastFullUnix(true, nowUnix-86400, nowUnix)
    tests.AssertEquals(t, true, isFullRefresh)
    tests.AssertEquals(t, nowUnix, lastFullUnix)
}

func TestExposedComponentsCount(t *testing.T) {
    previousComponents := getPreviousComponents(t,
        getComponentEntity("web", "nginx", "1.27.1", true),
        getComponentEntity("db", "mariadb", "11.4.2", false),
        getNativeEntity("/usr/sbin/sshd", "openssh", "9.2p1"),
    )
    tests.AssertEquals(t, 2, services.ExposedComponentsCounterGetInstance().GetExposedComponentsCount(previousComponents))
}
