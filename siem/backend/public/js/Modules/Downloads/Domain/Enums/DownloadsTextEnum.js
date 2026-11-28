import { ClientInstallEnum } from "/js/Modules/Projects/Domain/Enums/ClientInstallEnum.js";

import { DownloadsOsEnum } from "/js/Modules/Downloads/Domain/Enums/DownloadsOsEnum.js";

/**
 * Textos del camino feliz de Descargas (los ve una persona: en español).
 */
export const DownloadsTextEnum = Object.freeze({
    // cada sistema en el selector
    OS_LABELS: Object.freeze({
        [DownloadsOsEnum.LINUX]: "Linux",
        [DownloadsOsEnum.WINDOWS]: "Windows",
        [DownloadsOsEnum.MACOS]: "macOS",
    }),
    TOKEN_READY: "Token listo: va en los comandos del paso 2.",
    TOKEN_MISSING: "Sin token todavía: el instalador lo pedirá al ejecutarlo.",
    // agente elegido sin pegar token: {0} = nombre del agente, {1} = " (host · ruta)" o vacio si aun no se ha visto
    AGENT_SELECTED: "Agente {0}{1}: los comandos van sin token y el instalador conserva el de su .env al relanzarlo en ese servidor.",
    AGENT_SELECTED_NOTE: "En un servidor nuevo no hay .env: pega su token o renuévalo aquí (el anterior deja de valer).",
    RENEW_TOKEN: "Renovar token y usarlo",
    CONFIRM_RENEW_TOKEN: "¿Token nuevo? El actual deja de valer: el agente que ya lo use dejará de enviar hasta poner el nuevo en su .env.",
    CONFIRM_RENEW_TOKEN_YES: "Sí, renovar",
    CONFIRM_CANCEL: "Cancelar",
    // token renovado desde aqui: {0} = nombre del agente
    TOKEN_RENEWED: "Token de {0} renovado: el anterior ya no vale.",
    TOKEN_RENEWED_NOTE: "Ya va en los comandos del paso 2. Es la única vez que se ve: cópialo si lo vas a necesitar.",
    // primera opcion del desplegable de agentes del paso 1
    AGENT_PLACEHOLDER: "elige agente",
    // alta hecha en el modal abierto desde aqui: {0} = nombre del agente
    AGENT_CREATED: "Agente {0} creado.",
    AGENT_CREATED_TOKEN_NOTE: "Su token ya va en los comandos del paso 2. Es la única vez que se ve: si cierras esta página sin instalarlo, tendrás que borrar el agente y crear otro.",
    // lo que hace el instalador asistido, para que se sepa antes de lanzarlo
    INSTALLER_DOES: Object.freeze([
        "pide lo que falte (dirección del panel, token)",
        "descarga el binario de este panel y comprueba su sha256",
        "escribe el .env y prueba la conexión con el panel",
        "lo deja arrancando con el sistema (systemd en Linux, tarea programada en Windows)",
    ]),
    MACOS_TROUBLESHOOTING_TITLE: "Si falla en Mac",
    MACOS_TROUBLESHOOTING_INTRO: `El binario de macOS se compila desde Linux (Go lo permite sin un Mac), pero no está firmado por Apple ni se ha probado aún en un Mac de verdad. Estos son los fallos esperables y cómo salir de ellos. <ruta> es la carpeta del agente: ${ClientInstallEnum.LINUX_FOLDER} con el instalador, ${ClientInstallEnum.MACOS_FOLDER} siguiendo el paso a paso.`,
    // {problem, fix, code?}: code = comando para copiar ("" = sin comando)
    MACOS_TROUBLESHOOTING: Object.freeze([
        Object.freeze({
            problem: "«No se puede abrir porque Apple no puede comprobar si contiene software malicioso»",
            fix: "Es Gatekeeper: el binario no está firmado ni notarizado por Apple. El instalador ya le quita la marca de cuarentena; si lo descargaste a mano, quítasela tú. Desde el escritorio también vale: Ajustes del Sistema › Privacidad y seguridad › «Abrir igualmente».",
            code: "sudo xattr -d com.apple.quarantine <ruta>/siem-client",
        }),
        Object.freeze({
            problem: "«zsh: killed» o «Killed: 9» nada más ejecutarlo",
            fix: "macOS mata en Apple Silicon los binarios sin firma válida (pasa si se ha copiado o modificado). Fírmalo en local (firma ad hoc, sin cuenta de Apple) y vuelve a lanzarlo.",
            code: "sudo codesign --force --sign - <ruta>/siem-client",
        }),
        Object.freeze({
            problem: "«bad CPU type in executable»",
            fix: "El binario es solo para Mac con Apple Silicon (M1 o posterior). En un Mac con procesador Intel no arranca: hace falta otra compilación (darwin/amd64), aún no publicada.",
            code: "",
        }),
        Object.freeze({
            problem: "No arranca solo al reiniciar el Mac",
            fix: "El instalador deja el servicio con systemd en Linux y una tarea programada en Windows, pero en macOS todavía no crea el LaunchDaemon: tras instalarlo, arráncalo a mano (o crea tú el LaunchDaemon).",
            code: "cd <ruta> && sudo ./siem-client agent-run",
        }),
        Object.freeze({
            problem: "Los monitores de cpu, memoria, disco o red salen como «no disponible»",
            fix: "Esas métricas del host solo se leen en Linux (/proc). En macOS el agente sí vigila logs (patrón de log), carpetas y comandos, y envía el latido.",
            code: "",
        }),
        Object.freeze({
            problem: "El agente sale como «nunca visto» en el panel",
            fix: "Comprueba que el Mac llega al panel y que el token es bueno: config-sync baja la configuración y falla si la url o el token no valen.",
            code: "cd <ruta> && sudo ./siem-client config-sync",
        }),
    ]),
});
