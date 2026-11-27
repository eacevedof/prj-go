package repositories

import (
    "errors"
    "io/fs"
    "os"
    "path/filepath"
    "strconv"
    "strings"

    "siem-client/src/modules/infraversions/domain/enums"
)

// ProcessCgroupReaderProcRepository que procesos viven dentro de un contenedor, por su <proc>/<pid>/cgroup.
type ProcessCgroupReaderProcRepository struct{}

func ProcessCgroupReaderProcRepositoryGetInstance() *ProcessCgroupReaderProcRepository {
    return &ProcessCgroupReaderProcRepository{}
}

// GetNotHostPids de los pids dados, los que NO se pueden dar por procesos del host: los de un contenedor
// (ContainerCgroupMarkEnum), los que han terminado (cgroup que ya no existe) y los de un cgroup que no se puede leer.
// Un cgroup ilegible nunca cuenta como del host: el agente (root) acabaria lanzando `--version` sobre el binario de la
// ruta de un contenedor. Esos se devuelven ademas aparte (unreadablePids) para avisarlos (siem-howto §2.8).
func (r *ProcessCgroupReaderProcRepository) GetNotHostPids(procPath string, pids []int) (map[int]bool, []int) {
    notHostPids := map[int]bool{}
    unreadablePids := []int{}
    for _, pid := range pids {
        rawCgroup, err := os.ReadFile(filepath.Join(procPath, strconv.Itoa(pid), enums.InfraPathEnum.CGROUP_FILE))
        if errors.Is(err, fs.ErrNotExist) {
            // el proceso ha terminado entre la foto de sockets y esta lectura: ya no escucha
            notHostPids[pid] = true
            continue
        }
        if err != nil {
            notHostPids[pid] = true
            unreadablePids = append(unreadablePids, pid)
            continue
        }
        cgroup := strings.ToLower(string(rawCgroup))
        for _, containerMark := range enums.ContainerCgroupMarkEnum {
            if strings.Contains(cgroup, containerMark) {
                notHostPids[pid] = true
                break
            }
        }
    }
    return notHostPids, unreadablePids
}
