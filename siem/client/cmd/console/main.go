// Consola de siem-client (mismo esqueleto que task-go). go run ./cmd/console help
package main

import (
    "fmt"
    "os"

    "siem-client/src/core/config"
    "siem-client/console"

    sharedcommands "siem-client/src/modules/shared/infrastructure/commands"
)

func main() {
    if err := config.AppbootLoadenv(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(sharedcommands.EXIT_CODE_INFRASTRUCTURE_ERROR)
    }
    ConsoleMainGetInstance(os.Args, console.GetCommands()).Exec()
}
