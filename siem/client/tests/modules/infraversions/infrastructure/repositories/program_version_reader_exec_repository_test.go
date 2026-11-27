package repositories

import (
    "os/exec"
    "path/filepath"
    "testing"

    "siem-client/src/modules/infraversions/infrastructure/repositories"
    "siem-client/tests"
)

// 23: un codigo de salida distinto de 0 no es un error, la salida vale (java -version, sshd -V); lo que no arranca, si.
func TestVersionOutputKeepsTextOnExitCodeAndFailsWhenItCannotRun(t *testing.T) {
    shellPath, err := exec.LookPath("sh")
    if err != nil {
        t.Skip("sin sh en este sistema")
    }
    programVersionReaderExecRepository := repositories.ProgramVersionReaderExecRepositoryGetInstance()

    versionOutput, err := programVersionReaderExecRepository.GetVersionOutput(shellPath, []string{"-c", "echo OpenSSH_9.2p1 >&2; exit 1"})
    tests.AssertNil(t, err)
    tests.AssertEquals(t, "OpenSSH_9.2p1\n", versionOutput)

    versionOutput, err = programVersionReaderExecRepository.GetVersionOutput(filepath.Join(t.TempDir(), "missing"), []string{"-v"})
    tests.AssertNotEmpty(t, err)
    tests.AssertEquals(t, "", versionOutput)
}
