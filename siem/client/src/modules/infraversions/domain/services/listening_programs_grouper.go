package services

import (
    "slices"
    "strings"

    sharedservices "siem-client/src/modules/shared/domain/services"

    connectionsentities "siem-client/src/modules/connections/domain/entities"

    "siem-client/src/modules/infraversions/domain/enums"
    "siem-client/src/modules/infraversions/domain/entities"
)

// ListeningProgramsGrouper de la foto de sockets (modulo connections) se queda con los que escuchan y los junta por
// programa. Fuera: los de un proceso que no se ha podido leer (sin root), docker-proxy (sus puertos ya salen en el
// contenedor) y los pids excluidos (procesos dentro de un contenedor y el propio agente).
type ListeningProgramsGrouper struct{}

func ListeningProgramsGrouperGetInstance() *ListeningProgramsGrouper {
    return &ListeningProgramsGrouper{}
}

// GetListeningProgramEntities ordenados por nombre de programa (el orden de los eventos no baila entre pasadas).
func (g *ListeningProgramsGrouper) GetListeningProgramEntities(connectionEntities []*connectionsentities.ConnectionEntity, excludedPids map[int]bool) []*entities.ListeningProgramEntity {
    listeningProgramEntityByKey := map[string]*entities.ListeningProgramEntity{}
    for _, connectionEntity := range connectionEntities {
        processEntity := connectionEntity.GetProcessEntity()
        if !connectionEntity.IsListening() || processEntity.IsUnknown() || excludedPids[processEntity.GetPid()] {
            continue
        }
        listeningProgramEntity := entities.ListeningProgramEntityFromPrimitives(map[string]any{
            enums.ListeningProgramKeyEnum.PID:          processEntity.GetPid(),
            enums.ListeningProgramKeyEnum.PROCESS_NAME: processEntity.GetName(),
            enums.ListeningProgramKeyEnum.EXE:          processEntity.GetExe(),
        })
        if listeningProgramEntity.GetProgramName() == enums.InfraPathEnum.DOCKER_PROXY_EXE {
            continue
        }
        programKey := listeningProgramEntity.GetExe()
        if programKey == "" {
            programKey = listeningProgramEntity.GetProcessName()
        }
        if previousListeningProgramEntity := listeningProgramEntityByKey[programKey]; previousListeningProgramEntity != nil {
            listeningProgramEntity = previousListeningProgramEntity
        }
        socketEntity := connectionEntity.GetSocketEntity()
        listeningProgramEntity.AddPort(
            sharedservices.Tr(enums.InfraFormatEnum.NATIVE_PORT, socketEntity.GetLocalEndpoint(), socketEntity.GetProtocol()),
            socketEntity.IsLoopback(),
            processEntity.GetPid(),
        )
        listeningProgramEntityByKey[programKey] = listeningProgramEntity
    }

    listeningProgramEntities := []*entities.ListeningProgramEntity{}
    for _, listeningProgramEntity := range listeningProgramEntityByKey {
        listeningProgramEntities = append(listeningProgramEntities, listeningProgramEntity)
    }
    slices.SortFunc(listeningProgramEntities, func(left *entities.ListeningProgramEntity, right *entities.ListeningProgramEntity) int {
        return strings.Compare(left.GetProgramName()+left.GetExe(), right.GetProgramName()+right.GetExe())
    })
    return listeningProgramEntities
}
