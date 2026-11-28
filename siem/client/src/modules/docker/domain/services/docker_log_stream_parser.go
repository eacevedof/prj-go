package services

import (
    "bytes"
    "encoding/binary"
    "strings"
    "time"

    "siem-client/src/modules/docker/domain/enums"
    "siem-client/src/modules/docker/domain/entities"
)

// DockerLogStreamParser lee la respuesta de GET /containers/{id}/logs?timestamps=1. Un contenedor sin TTY la manda
// multiplexada en tramas ([stream, 0, 0, 0, tamaño uint32 big-endian] + datos); con TTY, texto tal cual (todo stdout).
// Cada linea empieza por la marca de tiempo RFC3339Nano y un espacio. Una linea sin marca valida se queda con la de la
// linea anterior (no se pierde).
type DockerLogStreamParser struct{}

func DockerLogStreamParserGetInstance() *DockerLogStreamParser {
    return &DockerLogStreamParser{}
}

// GetTtyContainerLogLineEntities el log de un contenedor con TTY: texto tal cual, todo stdout.
func (p *DockerLogStreamParser) GetTtyContainerLogLineEntities(body []byte) []*entities.ContainerLogLineEntity {
    return p.getLineEntities(enums.DockerLogStreamEnum.STDOUT, string(body))
}

// GetMultiplexedContainerLogLineEntities el log de un contenedor sin TTY: en tramas, salvo que el cuerpo no empiece por
// una (vacio o texto): entonces se lee como el de un TTY.
func (p *DockerLogStreamParser) GetMultiplexedContainerLogLineEntities(body []byte) []*entities.ContainerLogLineEntity {
    if !p.isMultiplexed(body) {
        return p.GetTtyContainerLogLineEntities(body)
    }

    // las tramas de un mismo stream se juntan antes de partir en lineas: una linea larga puede venir en varias tramas
    textByStream := map[string]*strings.Builder{enums.DockerLogStreamEnum.STDOUT: {}, enums.DockerLogStreamEnum.STDERR: {}}
    streamsInOrder := []string{}
    for len(body) >= enums.DockerLogStreamEnum.FRAME_HEADER_LENGTH {
        frameLength := int(binary.BigEndian.Uint32(body[enums.DockerLogStreamEnum.FRAME_SIZE_OFFSET:enums.DockerLogStreamEnum.FRAME_HEADER_LENGTH]))
        if enums.DockerLogStreamEnum.FRAME_HEADER_LENGTH+frameLength > len(body) {
            frameLength = len(body) - enums.DockerLogStreamEnum.FRAME_HEADER_LENGTH
        }
        stream := enums.DockerLogStreamEnum.STDOUT
        if body[0] == enums.DockerLogStreamEnum.FRAME_STDERR {
            stream = enums.DockerLogStreamEnum.STDERR
        }
        if textByStream[stream].Len() == 0 {
            streamsInOrder = append(streamsInOrder, stream)
        }
        textByStream[stream].Write(body[enums.DockerLogStreamEnum.FRAME_HEADER_LENGTH : enums.DockerLogStreamEnum.FRAME_HEADER_LENGTH+frameLength])
        body = body[enums.DockerLogStreamEnum.FRAME_HEADER_LENGTH+frameLength:]
    }

    lineEntities := []*entities.ContainerLogLineEntity{}
    for _, stream := range streamsInOrder {
        lineEntities = append(lineEntities, p.getLineEntities(stream, textByStream[stream].String())...)
    }
    // stdout y stderr intercalados por su hora real
    p.sortByOccurredAt(lineEntities)
    return lineEntities
}

func (p *DockerLogStreamParser) getLineEntities(stream string, text string) []*entities.ContainerLogLineEntity {
    lineEntities := []*entities.ContainerLogLineEntity{}
    var lastOccurredAt time.Time
    lineBreak := enums.DockerLogStreamEnum.LINE_BREAK
    for _, rawLine := range strings.Split(strings.ReplaceAll(text, enums.DockerLogStreamEnum.WINDOWS_LINE_BREAK, lineBreak), lineBreak) {
        occurredAt, lineText := p.getTimestampAndText(rawLine)
        if occurredAt.IsZero() {
            occurredAt = lastOccurredAt
        }
        lastOccurredAt = occurredAt
        if strings.TrimSpace(lineText) == "" || occurredAt.IsZero() {
            continue
        }
        lineEntities = append(lineEntities, entities.ContainerLogLineEntityFromPrimitives(stream, occurredAt, strings.TrimRight(lineText, enums.DockerLogStreamEnum.TRAILING_BLANKS)))
    }
    return lineEntities
}

func (p *DockerLogStreamParser) getTimestampAndText(rawLine string) (time.Time, string) {
    timestamp, lineText, hasSpace := strings.Cut(rawLine, enums.DockerLogStreamEnum.TIMESTAMP_SEPARATOR)
    if !hasSpace {
        timestamp, lineText = rawLine, ""
    }
    occurredAt, err := time.Parse(time.RFC3339Nano, timestamp)
    if err != nil {
        return time.Time{}, rawLine
    }
    return occurredAt.UTC(), lineText
}

// sortByOccurredAt insercion estable: pocas lineas por pasada y casi siempre ya ordenadas.
func (p *DockerLogStreamParser) sortByOccurredAt(lineEntities []*entities.ContainerLogLineEntity) {
    for i := 1; i < len(lineEntities); i++ {
        for j := i; j > 0 && lineEntities[j].GetOccurredAt().Before(lineEntities[j-1].GetOccurredAt()); j-- {
            lineEntities[j], lineEntities[j-1] = lineEntities[j-1], lineEntities[j]
        }
    }
}

// isMultiplexed true si el cuerpo empieza por una cabecera de trama (primer byte 1 o 2 y tres ceros): un cuerpo vacio
// o de texto se lee tal cual aunque el contenedor diga que no tiene TTY.
func (p *DockerLogStreamParser) isMultiplexed(body []byte) bool {
    return len(body) >= enums.DockerLogStreamEnum.FRAME_HEADER_LENGTH && (body[0] == enums.DockerLogStreamEnum.FRAME_STDOUT || body[0] == enums.DockerLogStreamEnum.FRAME_STDERR) && bytes.Equal(body[1:enums.DockerLogStreamEnum.FRAME_SIZE_OFFSET], []byte{0, 0, 0})
}
