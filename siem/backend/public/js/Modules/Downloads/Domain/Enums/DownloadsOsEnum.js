import { IconEnum } from "/js/Modules/Shared/Domain/Enums/IconEnum.js";

/**
 * Sistemas para los que hay binario del agente (el campo os de cada descarga). LABELS: lo que se ve en el selector.
 */
export const DownloadsOsEnum = Object.freeze({
    LINUX: "linux",
    WINDOWS: "windows",
    MACOS: "macos",
    LABELS: Object.freeze({
        linux: "Linux",
        windows: "Windows",
        macos: "macOS",
    }),
    // icono de cada sistema en el selector: IconEnum
    ICONS: Object.freeze({
        linux: IconEnum.OS_LINUX,
        windows: IconEnum.OS_WINDOWS,
        macos: IconEnum.OS_MACOS,
    }),
});
