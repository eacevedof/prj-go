package workers

import (
    "fmt"
    "time"

    "siem-backend/src/modules/shared/infrastructure/traits"
    "siem-backend/src/modules/shared/infrastructure/repositories/configuration"

    "siem-backend/src/modules/cves/domain/enums"
    "siem-backend/src/modules/cves/application/checkcves"
)

// CheckCvesWorker el "controller" de la pasada de CVE dentro de la API: lo dispara el reloj. La primera pasada va al
// poco de arrancar (FIRST_CHECK_DELAY_SECONDS) y despues cada APP_CVE_CHECK_INTERVAL_SECONDS (4 h por defecto). Como
// todo controller, es el unico que captura: un fallo se loguea y la siguiente pasada lo vuelve a intentar.
type CheckCvesWorker struct {
    traits.LogTrait
    intervalSeconds int
}

func CheckCvesWorkerGetInstance() *CheckCvesWorker {
    return &CheckCvesWorker{
        LogTrait:        traits.NewLogTrait(nil),
        intervalSeconds: configuration.GetInstance().GetCveCheckIntervalSeconds(),
    }
}

// IsEnabled APP_CVE_CHECK_INTERVAL_SECONDS=0 apaga el worker (se lanza a mano con ./console cve-check).
func (w *CheckCvesWorker) IsEnabled() bool {
    return w.intervalSeconds > 0
}

// Run bucle sin fin: se lanza en su propia goroutine al arrancar la API.
func (w *CheckCvesWorker) Run() {
    time.Sleep(time.Duration(enums.CvesLimitEnum.FIRST_CHECK_DELAY_SECONDS) * time.Second)
    w.checkCves()
    ticker := time.NewTicker(time.Duration(w.intervalSeconds) * time.Second)
    defer ticker.Stop()
    for range ticker.C {
        w.checkCves()
    }
}

func (w *CheckCvesWorker) checkCves() {
    const logTitle = "CheckCvesWorker.checkCves"
    defer func() {
        if recovered := recover(); recovered != nil {
            w.LogException(fmt.Errorf("%v", recovered), logTitle)
        }
    }()

    checkCvesResultDto, err := checkcves.CheckCvesServiceGetInstance().Invoke(checkcves.CheckCvesDtoFromPrimitives(map[string]any{}))
    if err != nil {
        w.LogException(err, logTitle)
        return
    }
    if len(checkCvesResultDto.GetErrors()) > 0 {
        w.LogWarning(checkCvesResultDto.ToArray(), logTitle+" source errors")
    }
}
