import { HttpCodeEnum } from "/js/Modules/Shared/Domain/Enums/HttpCodeEnum.js";
import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { Subscriber } from "/js/Modules/Shared/Infrastructure/Components/Subscriber.js";

import { SessionEventEnum } from "/js/Modules/Session/Domain/Enums/SessionEventEnum.js";

import { ProjectsEventEnum } from "/js/Modules/Projects/Domain/Enums/ProjectsEventEnum.js";
import { ProjectsMessageEnum } from "/js/Modules/Projects/Domain/Enums/ProjectsMessageEnum.js";
import { GetProjectInstalledClientsDto } from "/js/Modules/Projects/Application/GetProjectInstalledClients/GetProjectInstalledClientsDto.js";
import { GetProjectInstalledClientsService } from "/js/Modules/Projects/Application/GetProjectInstalledClients/GetProjectInstalledClientsService.js";
import { ProjectDeleteDialogView } from "/js/Modules/Projects/Infrastructure/Views/ProjectDeleteDialogView.js";
import { ProjectsException } from "/js/Modules/Projects/Domain/Exceptions/ProjectsException.js";

/**
 * Abre el modal de borrar un proyecto ("Borrar" de la tabla o del detalle) y, mientras se escribe el nombre, pide donde
 * esta instalado el siem-client de cada agente (GetProjectInstalledClientsService: host y ruta) para enseñarlo ANTES
 * de borrar.
 */
export class OpenDeleteProjectDialogController {

    #dispatcher;
    #sessionStorer;
    #subscriber;
    #projectDeleteDialogView;

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#sessionStorer = SessionStorer.getInstance();
        this.#subscriber = Subscriber.getInstance();
        this.#projectDeleteDialogView = ProjectDeleteDialogView.getInstance();
    }

    /**
     * @returns {OpenDeleteProjectDialogController}
     */
    static getInstance() {
        return new OpenDeleteProjectDialogController();
    }

    init() {
        this.#subscriber.subscribe(ProjectsEventEnum.DELETE_PROJECT_DIALOG_REQUESTED, (request) => this.invoke(request));
    }

    /**
     * @param {{projectUuid: string, projectName: string}} request
     */
    async invoke(request) {
        this.#projectDeleteDialogView.open(request);
        try {
            const getProjectInstalledClientsResultDto = await GetProjectInstalledClientsService.getInstance().invoke(
                GetProjectInstalledClientsDto.fromPrimitives({
                    dashboardToken: this.#sessionStorer.getDashboardToken(),
                    projectUuid: request.projectUuid,
                })
            );
            this.#projectDeleteDialogView.renderInstalledClients(
                getProjectInstalledClientsResultDto.getProjectUuid(), getProjectInstalledClientsResultDto.getInstalledClients()
            );
        }
        catch (error) {
            if (error instanceof ProjectsException && error.getCode() === HttpCodeEnum.UNAUTHORIZED) {
                this.#projectDeleteDialogView.close();
                this.#dispatcher.dispatch(SessionEventEnum.SESSION_EXPIRED);
                return;
            }
            if (!(error instanceof ProjectsException)) console.error("OpenDeleteProjectDialogController.invoke", error);
            this.#projectDeleteDialogView.renderInstalledClientsError(
                String(request.projectUuid ?? ""), error instanceof ProjectsException ? error.getErrors() : [ProjectsMessageEnum.UNEXPECTED_ERROR]
            );
        }
    }
}
