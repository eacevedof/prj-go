package collectcontainerlogs

import (
    sharedservices "siem-client/src/modules/shared/domain/services"
)

// CollectContainerLogsDto que contenedores se leen sale de siem-client.json (logs_include / logs_exclude); el comando
// solo pasa el hostname de la maquina que ejecuta el agente: dentro de un contenedor es su id corto y asi el servicio
// no lee su propio log (bucle). Vacio = no se sabe (un host normal no casa con ningun id).
type CollectContainerLogsDto struct {
    hostname string
}

func CollectContainerLogsDtoFromPrimitives(primitives map[string]any) *CollectContainerLogsDto {
    return &CollectContainerLogsDto{
        hostname: sharedservices.GetTrimmedString(primitives, "hostname"),
    }
}

func (d *CollectContainerLogsDto) GetHostname() string {
    return d.hostname
}
