import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { SessionStorer } from "/js/Modules/Shared/Infrastructure/Components/SessionStorer.js";
import { LoadLayoutPreferencesController } from "/js/Modules/Shared/Infrastructure/Controllers/LoadLayoutPreferencesController.js";
import { RefreshScreenController } from "/js/Modules/Shared/Infrastructure/Controllers/RefreshScreenController.js";
import { SaveLayoutPreferencesController } from "/js/Modules/Shared/Infrastructure/Controllers/SaveLayoutPreferencesController.js";
import { CopyView } from "/js/Modules/Shared/Infrastructure/Views/CopyView.js";
import { HelpTipView } from "/js/Modules/Shared/Infrastructure/Views/HelpTipView.js";
import { LayoutView } from "/js/Modules/Shared/Infrastructure/Views/LayoutView.js";
import { NavigationView } from "/js/Modules/Shared/Infrastructure/Views/NavigationView.js";

import { SessionEventEnum } from "/js/Modules/Session/Domain/Enums/SessionEventEnum.js";
import { LogInController } from "/js/Modules/Session/Infrastructure/Controllers/LogInController.js";
import { LogOutController } from "/js/Modules/Session/Infrastructure/Controllers/LogOutController.js";
import { StartSessionController } from "/js/Modules/Session/Infrastructure/Controllers/StartSessionController.js";
import { AuthView } from "/js/Modules/Session/Infrastructure/Views/AuthView.js";
import { SessionView } from "/js/Modules/Session/Infrastructure/Views/SessionView.js";

import { CreateProjectController } from "/js/Modules/Projects/Infrastructure/Controllers/CreateProjectController.js";
import { DeleteProjectController } from "/js/Modules/Projects/Infrastructure/Controllers/DeleteProjectController.js";
import { FilterProjectsController } from "/js/Modules/Projects/Infrastructure/Controllers/FilterProjectsController.js";
import { OpenDeleteProjectDialogController } from "/js/Modules/Projects/Infrastructure/Controllers/OpenDeleteProjectDialogController.js";
import { UpdateProjectController } from "/js/Modules/Projects/Infrastructure/Controllers/UpdateProjectController.js";
import { ProjectDeleteDialogView } from "/js/Modules/Projects/Infrastructure/Views/ProjectDeleteDialogView.js";
import { ProjectDeletedView } from "/js/Modules/Projects/Infrastructure/Views/ProjectDeletedView.js";
import { ProjectFormView } from "/js/Modules/Projects/Infrastructure/Views/ProjectFormView.js";
import { ProjectsTableView } from "/js/Modules/Projects/Infrastructure/Views/ProjectsTableView.js";

import { CreateAgentController } from "/js/Modules/Agents/Infrastructure/Controllers/CreateAgentController.js";
import { DeleteAgentController } from "/js/Modules/Agents/Infrastructure/Controllers/DeleteAgentController.js";
import { FilterAgentsController } from "/js/Modules/Agents/Infrastructure/Controllers/FilterAgentsController.js";
import { FilterAllAgentsController } from "/js/Modules/Agents/Infrastructure/Controllers/FilterAllAgentsController.js";
import { ListAllAgentsController } from "/js/Modules/Agents/Infrastructure/Controllers/ListAllAgentsController.js";
import { RenewAgentTokenController } from "/js/Modules/Agents/Infrastructure/Controllers/RenewAgentTokenController.js";
import { UpdateAgentController } from "/js/Modules/Agents/Infrastructure/Controllers/UpdateAgentController.js";
import { AgentFormView } from "/js/Modules/Agents/Infrastructure/Views/AgentFormView.js";
import { AgentsListView } from "/js/Modules/Agents/Infrastructure/Views/AgentsListView.js";
import { AgentsTableView } from "/js/Modules/Agents/Infrastructure/Views/AgentsTableView.js";

import { CreateMonitorController } from "/js/Modules/Monitors/Infrastructure/Controllers/CreateMonitorController.js";
import { DeleteMonitorController } from "/js/Modules/Monitors/Infrastructure/Controllers/DeleteMonitorController.js";
import { FilterAllMonitorsController } from "/js/Modules/Monitors/Infrastructure/Controllers/FilterAllMonitorsController.js";
import { FilterMonitorsController } from "/js/Modules/Monitors/Infrastructure/Controllers/FilterMonitorsController.js";
import { ListAllMonitorsController } from "/js/Modules/Monitors/Infrastructure/Controllers/ListAllMonitorsController.js";
import { ListMonitorsController } from "/js/Modules/Monitors/Infrastructure/Controllers/ListMonitorsController.js";
import { UpdateMonitorController } from "/js/Modules/Monitors/Infrastructure/Controllers/UpdateMonitorController.js";
import { MonitorFormDialogView } from "/js/Modules/Monitors/Infrastructure/Views/MonitorFormDialogView.js";
import { MonitorsListView } from "/js/Modules/Monitors/Infrastructure/Views/MonitorsListView.js";
import { MonitorsTableView } from "/js/Modules/Monitors/Infrastructure/Views/MonitorsTableView.js";

import { FilterCvesController } from "/js/Modules/Cves/Infrastructure/Controllers/FilterCvesController.js";
import { GetCveController } from "/js/Modules/Cves/Infrastructure/Controllers/GetCveController.js";
import { ListCvesController } from "/js/Modules/Cves/Infrastructure/Controllers/ListCvesController.js";
import { CveDetailView } from "/js/Modules/Cves/Infrastructure/Views/CveDetailView.js";
import { CvesView } from "/js/Modules/Cves/Infrastructure/Views/CvesView.js";

import { SearchEventsController } from "/js/Modules/Events/Infrastructure/Controllers/SearchEventsController.js";
import { EventsFacetsView } from "/js/Modules/Events/Infrastructure/Views/EventsFacetsView.js";
import { EventsFiltersView } from "/js/Modules/Events/Infrastructure/Views/EventsFiltersView.js";
import { EventsHistogramView } from "/js/Modules/Events/Infrastructure/Views/EventsHistogramView.js";
import { EventsTableView } from "/js/Modules/Events/Infrastructure/Views/EventsTableView.js";

import { GetDashboardController } from "/js/Modules/Dashboard/Infrastructure/Controllers/GetDashboardController.js";
import { GetProjectDetailController } from "/js/Modules/Dashboard/Infrastructure/Controllers/GetProjectDetailController.js";
import { DashboardView } from "/js/Modules/Dashboard/Infrastructure/Views/DashboardView.js";
import { ProjectDetailView } from "/js/Modules/Dashboard/Infrastructure/Views/ProjectDetailView.js";

import { CreateInstallAgentController } from "/js/Modules/Downloads/Infrastructure/Controllers/CreateInstallAgentController.js";
import { GetDownloadsController } from "/js/Modules/Downloads/Infrastructure/Controllers/GetDownloadsController.js";
import { ListInstallAgentsController } from "/js/Modules/Downloads/Infrastructure/Controllers/ListInstallAgentsController.js";
import { RenewInstallAgentTokenController } from "/js/Modules/Downloads/Infrastructure/Controllers/RenewInstallAgentTokenController.js";
import { DownloadsView } from "/js/Modules/Downloads/Infrastructure/Views/DownloadsView.js";

import { ChangeCurrentProjectController } from "/js/Modules/Menu/Infrastructure/Controllers/ChangeCurrentProjectController.js";
import { LoadMenuController } from "/js/Modules/Menu/Infrastructure/Controllers/LoadMenuController.js";
import { RunMenuActionController } from "/js/Modules/Menu/Infrastructure/Controllers/RunMenuActionController.js";
import { MenuView } from "/js/Modules/Menu/Infrastructure/Views/MenuView.js";

import { ShowDocsController } from "/js/Modules/Docs/Infrastructure/Controllers/ShowDocsController.js";

const CSS_HIDDEN = "hidden";

/**
 * Arranque de la SPA (patron task-js, sin build ni dependencias): vistas (DOM) -> controllers (suscritos a sus
 * eventos) -> sesion. El token guardado en la pestaña se revalida contra la API; sin token, pantalla de entrada.
 * Es el punto de entrada: captura lo que no tenga a nadie mas que lo capture.
 */
const start = async function () {
    document.getElementById("p-app-loading")?.classList.add(CSS_HIDDEN);
    [
        NavigationView, LayoutView, CopyView, HelpTipView, AuthView, SessionView, MenuView,
        DashboardView, ProjectDetailView, ProjectsTableView, ProjectFormView, ProjectDeleteDialogView, ProjectDeletedView, AgentsTableView, AgentsListView, AgentFormView, MonitorsTableView, MonitorFormDialogView, MonitorsListView, CvesView, CveDetailView,
        EventsFiltersView, EventsHistogramView, EventsFacetsView, EventsTableView, DownloadsView,
    ].forEach((view) => view.getInstance().init());
    [
        LoadLayoutPreferencesController, SaveLayoutPreferencesController, RefreshScreenController, RunMenuActionController,
        LogInController, StartSessionController, LogOutController,
        GetDashboardController, GetProjectDetailController,
        FilterProjectsController, CreateProjectController, UpdateProjectController, OpenDeleteProjectDialogController, DeleteProjectController,
        FilterAgentsController, ListAllAgentsController, FilterAllAgentsController, CreateAgentController, UpdateAgentController, DeleteAgentController, RenewAgentTokenController,
        ListMonitorsController, ListAllMonitorsController, FilterAllMonitorsController, FilterMonitorsController, CreateMonitorController, UpdateMonitorController, DeleteMonitorController,
        ListCvesController, FilterCvesController, GetCveController,
        SearchEventsController,
        GetDownloadsController, ListInstallAgentsController, RenewInstallAgentTokenController, CreateInstallAgentController,
        LoadMenuController, ChangeCurrentProjectController,
        ShowDocsController,
    ].forEach((controller) => controller.getInstance().init());

    const dashboardToken = getStoredDashboardToken(SessionStorer.getInstance());
    if (!dashboardToken) {
        AuthView.getInstance().show();
        return;
    }
    Dispatcher.getInstance().dispatch(SessionEventEnum.LOG_IN_REQUESTED, { dashboardToken });
};

/**
 * Token guardado en la pestaña. Una sesion corrupta (JSON roto en sessionStorage) cuenta como ausente y se borra:
 * sale la entrada en vez de una pantalla en blanco. Se captura aqui, en el arranque, porque un componente no captura
 * (SessionStorer) y, una vez borrada, el resto de controllers ya leen una sesion valida o ninguna.
 * @param {SessionStorer} sessionStorer
 * @returns {string} "" si no hay sesion o estaba corrupta
 */
const getStoredDashboardToken = function (sessionStorer) {
    try {
        return sessionStorer.getDashboardToken();
    }
    catch (error) {
        console.error("main.getStoredDashboardToken", error);
        sessionStorer.removeSession();
        return "";
    }
};

start().catch((error) => {
    console.error("main.start", error);
});
