// API de siem-backend (esqueleto de task-go). go run ./cmd/api -addr=:8080
// Cuatro cosas en un proceso: la API (/api/v1/...), el front (public/), el worker que vacia ingest_queue y el que
// cruza el inventario de infra con las fuentes de CVE.
package main

import (
    "flag"
    "log"
    "net/http"
    "time"

    "siem-backend/src/core/config"
    "siem-backend/src/core/routes"

    ingestworkers "siem-backend/src/modules/ingest/infrastructure/workers"

    cvesworkers "siem-backend/src/modules/cves/infrastructure/workers"
)

func main() {
    listenAddress := flag.String("addr", ":8080", "direccion de escucha")
    flag.Parse()

    if err := config.AppbootLoadenv(); err != nil {
        log.Fatal(err)
    }

    processIngestQueueWorker := ingestworkers.ProcessIngestQueueWorkerGetInstance()
    if processIngestQueueWorker.IsEnabled() {
        go processIngestQueueWorker.Run()
    }
    checkCvesWorker := cvesworkers.CheckCvesWorkerGetInstance()
    if checkCvesWorker.IsEnabled() {
        go checkCvesWorker.Run()
    }

    server := &http.Server{
        Addr:              *listenAddress,
        Handler:           PublicFilesServerGetInstance(IndexMainGetInstance(routes.GetRoutes())),
        ReadHeaderTimeout: 10 * time.Second,
    }
    log.Printf("siem-backend api listening on %s (queue worker enabled: %t, cve worker enabled: %t)", *listenAddress, processIngestQueueWorker.IsEnabled(), checkCvesWorker.IsEnabled())
    log.Fatal(server.ListenAndServe())
}
