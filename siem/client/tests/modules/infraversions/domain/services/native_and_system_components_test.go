package services

import (
    "testing"

    "siem-client/src/modules/infraversions/domain/entities"
    "siem-client/src/modules/infraversions/domain/services"
    "siem-client/tests"
)

func TestKnownProgramsAreResolvedByPrefix(t *testing.T) {
    nativeComponentBuilder := services.NativeComponentBuilderGetInstance()
    tests.AssertEquals(t, "php", nativeComponentBuilder.GetRuleOrNil("php-fpm8.2").GetProduct())
    tests.AssertEquals(t, "python", nativeComponentBuilder.GetRuleOrNil("python3.11").GetProduct())
    tests.AssertEquals(t, "openssh", nativeComponentBuilder.GetRuleOrNil("sshd").GetProduct())
    tests.AssertEquals(t, true, nativeComponentBuilder.GetRuleOrNil("cupsd") == nil)
}

func TestMysqldThatSaysMariadbIsMariadb(t *testing.T) {
    nativeComponentBuilder := services.NativeComponentBuilderGetInstance()
    listeningProgramEntity := entities.ListeningProgramEntityFromPrimitives(map[string]any{"pid": 700, "process_name": "mysqld", "exe": "/usr/sbin/mysqld"})
    listeningProgramEntity.AddPort("0.0.0.0:3306/tcp", false, 700)
    componentEntity := nativeComponentBuilder.GetComponentEntity(
        listeningProgramEntity, nativeComponentBuilder.GetRuleOrNil("mysqld"), "mysqld  Ver 10.11.6-MariaDB-0+deb12u1 for debian-linux-gnu",
    )
    tests.AssertEquals(t, "mariadb", componentEntity.GetProduct())
    tests.AssertEquals(t, "10.11.6", componentEntity.GetVersion())
    tests.AssertEquals(t, "command", componentEntity.GetVersionSource())
    tests.AssertEquals(t, true, componentEntity.IsExposed())
    tests.AssertEquals(t, "native|/usr/sbin/mysqld|mariadb", componentEntity.GetKey())
}

func TestUnknownProgramIsListedWithoutVersion(t *testing.T) {
    listeningProgramEntity := entities.ListeningProgramEntityFromPrimitives(map[string]any{"pid": 500, "process_name": "cupsd", "exe": "/usr/sbin/cupsd"})
    listeningProgramEntity.AddPort("127.0.0.1:631/tcp", true, 500)
    componentEntity := services.NativeComponentBuilderGetInstance().GetComponentEntity(listeningProgramEntity, nil, "")
    tests.AssertEquals(t, "cupsd", componentEntity.GetProduct())
    tests.AssertEquals(t, "", componentEntity.GetVersion())
    tests.AssertEquals(t, false, componentEntity.IsExposed())
}

func TestSystemComponentsFromOsReleaseKernelAndDocker(t *testing.T) {
    osRelease := "PRETTY_NAME=\"Ubuntu 24.04.1 LTS\"\nNAME=\"Ubuntu\"\nVERSION_ID=\"24.04\"\nID=ubuntu\n"
    componentEntities := services.SystemComponentsBuilderGetInstance().GetComponentEntities(osRelease, "6.8.0-45-generic\n", "27.3.1")
    tests.AssertEquals(t, []string{"ubuntu 24.04 os-release", "linux 6.8.0-45-generic kernel", "docker 27.3.1 docker-api"}, getProductVersions(componentEntities))
    tests.AssertEquals(t, "Ubuntu 24.04.1 LTS", componentEntities[0].GetName())

    tests.AssertEquals(t, 0, len(services.SystemComponentsBuilderGetInstance().GetComponentEntities("", "", "")))
}

func getFileOwnershipEntity(path string, ownerUid int, permissions int, isDir bool) *entities.FileOwnershipEntity {
    return entities.FileOwnershipEntityFromPrimitives(map[string]any{
        "path": path, "owner_uid": ownerUid, "permissions": permissions, "is_regular_file": !isDir, "is_dir": isDir,
    })
}

func TestRootOwnedExecutableIsTrusted(t *testing.T) {
    tests.AssertEquals(t, true, services.ExecutableTrustCheckerGetInstance().IsTrusted([]*entities.FileOwnershipEntity{
        getFileOwnershipEntity("/usr/sbin/nginx", 0, 0o755, false),
        getFileOwnershipEntity("/usr/sbin", 0, 0o755, true),
        getFileOwnershipEntity("/usr", 0, 0o755, true),
        getFileOwnershipEntity("/", 0, 0o755, true),
    }))
}

// un usuario sin privilegios con ~/node escuchando en un puerto: root nunca debe lanzarlo
func TestUserOwnedOrWritableExecutableIsNotTrusted(t *testing.T) {
    executableTrustChecker := services.ExecutableTrustCheckerGetInstance()
    rootDirs := []*entities.FileOwnershipEntity{getFileOwnershipEntity("/home", 0, 0o755, true), getFileOwnershipEntity("/", 0, 0o755, true)}

    userBinary := append([]*entities.FileOwnershipEntity{
        getFileOwnershipEntity("/home/eve/node", 1000, 0o755, false),
        getFileOwnershipEntity("/home/eve", 1000, 0o755, true),
    }, rootDirs...)
    tests.AssertEquals(t, false, executableTrustChecker.IsTrusted(userBinary))

    // de root pero en un directorio de un usuario: puede cambiarlo por otro
    rootBinaryInUserDir := append([]*entities.FileOwnershipEntity{
        getFileOwnershipEntity("/home/eve/node", 0, 0o755, false),
        getFileOwnershipEntity("/home/eve", 1000, 0o755, true),
    }, rootDirs...)
    tests.AssertEquals(t, false, executableTrustChecker.IsTrusted(rootBinaryInUserDir))

    // de root pero escribible por el grupo o por otros (o en /tmp, 1777)
    groupWritable := []*entities.FileOwnershipEntity{getFileOwnershipEntity("/opt/node", 0, 0o775, false), getFileOwnershipEntity("/opt", 0, 0o755, true), getFileOwnershipEntity("/", 0, 0o755, true)}
    tests.AssertEquals(t, false, executableTrustChecker.IsTrusted(groupWritable))
    inTmp := []*entities.FileOwnershipEntity{getFileOwnershipEntity("/tmp/node", 0, 0o755, false), getFileOwnershipEntity("/tmp", 0, 0o777, true), getFileOwnershipEntity("/", 0, 0o755, true)}
    tests.AssertEquals(t, false, executableTrustChecker.IsTrusted(inTmp))

    // sin datos (no se ha podido leer) o el primero no es un fichero
    tests.AssertEquals(t, false, executableTrustChecker.IsTrusted([]*entities.FileOwnershipEntity{}))
    tests.AssertEquals(t, false, executableTrustChecker.IsTrusted(rootDirs))
    // sin owner_uid no cuenta como root
    tests.AssertEquals(t, false, executableTrustChecker.IsTrusted([]*entities.FileOwnershipEntity{
        entities.FileOwnershipEntityFromPrimitives(map[string]any{"path": "/usr/bin/node", "permissions": 0o755, "is_regular_file": true}),
    }))
}
