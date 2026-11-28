import { IconEnum } from "/js/Modules/Shared/Domain/Enums/IconEnum.js";

/**
 * Sistemas para los que hay binario del agente (el campo os de cada descarga). Lo que se ve en el selector:
 * DownloadsTextEnum.OS_LABELS.
 */
export const DownloadsOsEnum = Object.freeze({
    LINUX: "linux",
    WINDOWS: "windows",
    MACOS: "macos",
    // icono de cada sistema en el selector: IconEnum
    ICONS: Object.freeze({
        linux: IconEnum.OS_LINUX,
        windows: IconEnum.OS_WINDOWS,
        macos: IconEnum.OS_MACOS,
    }),
});
