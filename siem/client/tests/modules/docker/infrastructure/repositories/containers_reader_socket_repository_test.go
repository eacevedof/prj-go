package repositories

import (
    "net"
    "net/http"
    "path/filepath"
    "testing"

    "siem-client/src/modules/docker/infrastructure/repositories"
    "siem-client/tests"
)

// startDockerApi una API de Docker de mentira en un socket unix: dos contenedores en marcha y el inspect de "web" que
// falla (500).
func startDockerApi(t *testing.T) string {
    t.Helper()
    socketPath := filepath.Join(t.TempDir(), "docker.sock")
    listener, err := net.Listen("unix", socketPath)
    if err != nil {
        t.Skip("sin sockets unix en este sistema")
    }
    serveMux := http.NewServeMux()
    serveMux.HandleFunc("/containers/json", func(writer http.ResponseWriter, _ *http.Request) {
        _, _ = writer.Write([]byte(`[{"Id":"aaa","Names":["/db"]},{"Id":"bbb","Names":["/web"]}]`))
    })
    serveMux.HandleFunc("/containers/aaa/json", func(writer http.ResponseWriter, _ *http.Request) {
        _, _ = writer.Write([]byte(`{"Id":"aaa","Name":"/db"}`))
    })
    serveMux.HandleFunc("/containers/bbb/json", func(writer http.ResponseWriter, _ *http.Request) {
        http.Error(writer, "boom", http.StatusInternalServerError)
    })
    server := &http.Server{Handler: serveMux}
    go func() { _ = server.Serve(listener) }()
    t.Cleanup(func() { _ = server.Close() })
    return socketPath
}

// bug 38: un inspect que falla ya no desaparece en silencio: su nombre vuelve aparte, para que el inventario no lo de
// por borrado (removed) y luego por nuevo (detected).
func TestFailedInspectIsReturnedAsSkipped(t *testing.T) {
    socketPath := startDockerApi(t)
    inspects, skippedContainerNames, err := repositories.ContainersReaderSocketRepositoryGetInstance().GetRunningContainerInspects(socketPath)
    tests.AssertNil(t, err)
    tests.AssertEquals(t, 1, len(inspects))
    tests.AssertEquals(t, "/db", inspects[0]["Name"])
    tests.AssertEquals(t, []string{"web"}, skippedContainerNames)
}
