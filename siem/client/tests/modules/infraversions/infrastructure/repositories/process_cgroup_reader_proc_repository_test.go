package repositories

import (
    "os"
    "path/filepath"
    "testing"

    "siem-client/src/modules/infraversions/infrastructure/repositories"
    "siem-client/tests"
)

func writeCgroup(t *testing.T, procPath string, pid string, cgroup string) {
    t.Helper()
    tests.AssertNil(t, os.MkdirAll(filepath.Join(procPath, pid), 0o755))
    tests.AssertNil(t, os.WriteFile(filepath.Join(procPath, pid, "cgroup"), []byte(cgroup), 0o644))
}

// bug 37: un cgroup que no se puede leer no cuenta como del host (antes si: el agente lanzaba --version sobre la ruta
// de un contenedor). Fuera de los nativos y devuelto aparte para avisarlo; uno que ya no existe (proceso terminado),
// fuera sin aviso.
func TestUnreadableCgroupIsNotTheHost(t *testing.T) {
    procPath := t.TempDir()
    writeCgroup(t, procPath, "10", "0::/system.slice/nginx.service\n")
    writeCgroup(t, procPath, "20", "0::/system.slice/docker-0123abcd.scope\n")
    // un directorio en vez del fichero: ReadFile falla con un error que no es "no existe" (como un EACCES)
    tests.AssertNil(t, os.MkdirAll(filepath.Join(procPath, "30", "cgroup"), 0o755))

    notHostPids, unreadablePids := repositories.ProcessCgroupReaderProcRepositoryGetInstance().GetNotHostPids(procPath, []int{10, 20, 30, 40})
    tests.AssertEquals(t, map[int]bool{20: true, 30: true, 40: true}, notHostPids)
    tests.AssertEquals(t, []int{30}, unreadablePids)
}
