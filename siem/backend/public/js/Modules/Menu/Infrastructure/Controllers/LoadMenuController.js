import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { SessionEventEnum } from "/js/Modules/Session/Domain/Enums/SessionEventEnum.js";

import { GetProjectOptionsDto } from "/js/Modules/Projects/Application/GetProjectOptions/GetProjectOptionsDto.js";
import { GetProjectOptionsService } from "/js/Modules/Projects/Application/GetProjectOptions/GetProjectOptionsService.js";

import { AgentFormView } from "/js/Modules/Agents/Infrastructure/Views/AgentFormView.js";

import { MonitorFormDialogView } from "/js/Modules/Monitors/Infrastructure/Views/MonitorFormDialogView.js";

import { DashboardEventEnum } from "/js/Modules/Dashboard/Domain/Enums/DashboardEventEnum.js";
import { DashboardKeyEnum } from "/js/Modules/Dashboard/Domain/Enums/DashboardKeyEnum.js";
import { GetDashboardDto } from "/js/Modules/Dashboard/Application/GetDashboard/GetDashboardDto.js";
import { GetDashboardService } from "/js/Modules/Dashboard/Application/GetDashboard/GetDashboardService.js";

import { MenuView } from "/js/Modules/Menu/Infrastructure/Views/MenuView.js";

/**
 * Llena el menu lateral: la lista del selector de proyecto (A->Z, GetProjectOptionsService; queda elegido solo el que
 * se eligio antes en esta pestaña, nunca uno por su cuenta) y la version del backend al pie; y con la misma lista, el
 * desplegable "Proyecto" de las altas de agente y de monitor (Agents, Monitors: el menu es transversal). Se pide al
 * entrar (USER_LOGGED_IN, con GetDashboardService) y se renueva con cada pintado de la portada (DASHBOARD_RENDERED: tras
 * crear, editar o borrar un proyecto y en cada auto-refresco). Si la peticion falla, el menu se queda como estaba: el
 * error ya lo enseña la pantalla visible.
 */
export class LoadMenuController {

    #sessionStorer;
    #subscriber;
    #agentFormView;
    #monitorFormDialogView;
    #menuView;

    constructor() {
        this.#sessionStorer = SessionStorer.getInstance();
        this.#subscriber = Subscriber.getInstance();
        this.#agentFormView = AgentFormView.getInstance();
        this.#monitorFormDialogView = MonitorFormDialogView.getInstance();
        this.#menuView = MenuView.getInstance();
    }

    /**
     * @returns {LoadMenuController}
     */
    static getInstance() {
        return new LoadMenuController();
    }

    init() {
        this.#subscriber.subscribe(SessionEventEnum.USER_LOGGED_IN, () => this.invoke());
        this.#subscriber.subscribe(DashboardEventEnum.DASHBOARD_RENDERED, (request) => this.#render(request.projects ?? [], request.server ?? {}));
        this.#subscriber.subscribe(SessionEventEnum.USER_LOGGED_OUT, () => this.#menuView.reset());
    }

    async invoke() {
        try {
            const getDashboardResultDto = await GetDashboardService.getInstance().invoke(
                GetDashboardDto.fromPrimitives({
                    dashboardToken: this.#sessionStorer.getDashboardToken(),
                })
            );
            this.#render(getDashboardResultDto.getProjects(), getDashboardResultDto.getServer());
        }
        catch (error) {
            console.error("LoadMenuController.invoke", error);
        }
    }

    #render(projects, server) {
        const projectOptions = GetProjectOptionsService.getInstance().invoke(
            GetProjectOptionsDto.fromPrimitives({ projects })
        ).getProjectOptions();
        this.#menuView.renderProjects(projectOptions, this.#getStoredCurrentProjectUuid());
        this.#agentFormView.renderProjects(projectOptions);
        this.#monitorFormDialogView.renderProjects(projectOptions);
        this.#menuView.renderVersion(String(server[DashboardKeyEnum.APP_VERSION] ?? ""), String(server[DashboardKeyEnum.APP_ENV] ?? ""));
        this.#storeCurrentProjectUuid(this.#menuView.getCurrentProjectUuid());
    }

    #getStoredCurrentProjectUuid() {
        try {
            return this.#sessionStorer.getCurrentProjectUuid();
        }
        catch (error) {
            return "";
        }
    }

    #storeCurrentProjectUuid(projectUuid) {
        try {
            this.#sessionStorer.saveCurrentProjectUuid(projectUuid);
        }
        catch (error) {
            // sin sessionStorage el proyecto en curso vale hasta recargar
        }
    }
}
