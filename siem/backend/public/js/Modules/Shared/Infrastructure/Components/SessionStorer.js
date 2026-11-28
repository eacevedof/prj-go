const SESSION_KEY = "siem-dashboard-session";
// proyecto en curso del submenu de Proyectos (MenuView): sobrevive a recargar, no a cerrar la pestaña
const CURRENT_PROJECT_KEY = "siem-current-project";

/**
 * Sesion del dashboard en sessionStorage (se borra al cerrar la pestaña): el token del dashboard
 * (APP_DASHBOARD_TOKEN del backend) y el proyecto en curso del menu. Como todo componente no captura: si el navegador
 * bloquea sessionStorage el error sube al controller.
 */
export class SessionStorer {

    /**
     * @returns {SessionStorer}
     */
    static getInstance() {
        return new SessionStorer();
    }

    /**
     * @returns {{dashboardToken: string}|null}
     */
    getSession() {
        const session = JSON.parse(sessionStorage.getItem(SESSION_KEY) ?? "null");
        return session?.dashboardToken ? session : null;
    }

    /**
     * @returns {string}
     */
    getDashboardToken() {
        return this.getSession()?.dashboardToken ?? "";
    }

    /**
     * @param {{dashboardToken: string}} session
     */
    saveSession(session) {
        sessionStorage.setItem(SESSION_KEY, JSON.stringify(session));
    }

    removeSession() {
        sessionStorage.removeItem(SESSION_KEY);
        sessionStorage.removeItem(CURRENT_PROJECT_KEY);
    }

    /**
     * @returns {string} project_uuid del proyecto en curso del menu; "" si no hay
     */
    getCurrentProjectUuid() {
        return sessionStorage.getItem(CURRENT_PROJECT_KEY) ?? "";
    }

    /**
     * @param {string} projectUuid
     */
    saveCurrentProjectUuid(projectUuid) {
        sessionStorage.setItem(CURRENT_PROJECT_KEY, projectUuid);
    }
}
