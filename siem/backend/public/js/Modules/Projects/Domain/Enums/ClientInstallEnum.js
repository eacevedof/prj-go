const LINUX_FOLDER = "/opt/gosiem-client";
const WINDOWS_FOLDER = "C:\\programs\\gosiem-client";

/**
 * Lo que deja el instalador del siem-client en cada sistema (client/install/install.sh e install.ps1, y el paso a paso
 * de Descargas): el nombre del servicio / tarea programada y las carpetas. Lo leen Projects (desinstalar al borrar) y
 * Downloads (instalar).
 */
export const ClientInstallEnum = Object.freeze({
    SERVICE_NAME: "siem-client",
    LINUX_FOLDER,
    WINDOWS_FOLDER,
    // sin instalador para macOS: la del paso a paso de Descargas
    MACOS_FOLDER: "/usr/local/gosiem-client",
    // carpetas que crea el instalador: solo si el ejecutable vive en una carpeta con uno de estos nombres se propone
    // borrarla entera (si alguien lo puso en /usr/local/bin, se borra el binario, nunca la carpeta). gosiem-client desde
    // backend 0.10.0; siem-client, la de los agentes instalados antes
    INSTALL_DIR_NAMES: Object.freeze(["gosiem-client", "siem-client"]),
    DEFAULT_PATH_LINUX: `${LINUX_FOLDER}/siem-client`,
    DEFAULT_PATH_WINDOWS: `${WINDOWS_FOLDER}\\siem-client.exe`,
});
