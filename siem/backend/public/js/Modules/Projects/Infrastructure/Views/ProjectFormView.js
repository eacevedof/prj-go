import { Dispatcher } from "/js/Modules/Shared/Infrastructure/Components/Dispatcher.js";
import { TextFormatter } from "/js/Modules/Shared/Infrastructure/Components/TextFormatter.js";

import { ProjectsEventEnum } from "/js/Modules/Projects/Domain/Enums/ProjectsEventEnum.js";
import { ProjectsKeyEnum } from "/js/Modules/Projects/Domain/Enums/ProjectsKeyEnum.js";
import { ProjectsTextEnum } from "/js/Modules/Projects/Domain/Enums/ProjectsTextEnum.js";

const CSS_HIDDEN = "hidden";

/**
 * Modal "Crear proyecto" (<dialog> nativo, como el de monitores; el mismo para editar, con project_uuid oculto). Lo
 * abren el boton "Crear proyecto" de la portada, el del menu y "Editar" de la tabla. Se cierra con la
 * X, con Cancelar o con Esc, y al cerrarse vuelve a alta y vacio. Ctrl+Enter (Cmd+Enter) guarda desde cualquier campo.
 * Es html fijo: el auto-refresco de la portada no lo repinta y lo que se este escribiendo no se pierde.
 * Una sola instancia: guarda las referencias al DOM y el id del proyecto que se edita.
 */
export class ProjectFormView {

    static #instance = null;

    #dispatcher;
    #textFormatter;
    #elements = {};
    // project_id del proyecto que se edita (va en el titulo); "" = alta
    #editingProjectId = "";

    constructor() {
        this.#dispatcher = Dispatcher.getInstance();
        this.#textFormatter = TextFormatter.getInstance();
    }

    /**
     * @returns {ProjectFormView}
     */
    static getInstance() {
        ProjectFormView.#instance ??= new ProjectFormView();
        return ProjectFormView.#instance;
    }

    init() {
        this.#elements = {
            buttonProjectNew: document.getElementById("button-project-new"),
            dialogProject: document.getElementById("dialog-project"),
            h2ProjectForm: document.getElementById("h2-project-form"),
            buttonProjectClose: document.getElementById("button-project-close"),
            formProject: document.getElementById("form-project"),
            hiddenProjectUuid: document.getElementById("hidden-project-uuid"),
            inputProjectName: document.getElementById("input-project-name"),
            textareaProjectDescription: document.getElementById("textarea-project-description"),
            buttonProjectSubmit: document.getElementById("button-project-submit"),
            buttonProjectCancel: document.getElementById("button-project-cancel"),
            pProjectFormErrors: document.getElementById("p-project-form-errors"),
        };
        this.#elements.buttonProjectNew.addEventListener("click", () => this.openCreate());
        this.#elements.buttonProjectClose.addEventListener("click", () => this.reset());
        this.#elements.buttonProjectCancel.addEventListener("click", () => this.reset());
        // Esc cierra el modal sin pasar por reset: al cerrarse por cualquier via, vuelve a alta
        this.#elements.dialogProject.addEventListener("close", () => this.#clear());
        this.#elements.formProject.addEventListener("submit", (event) => this.#onProjectSubmit(event));
        this.#elements.formProject.addEventListener("keydown", (event) => this.#onProjectFormKeydown(event));
        this.#renderFormTitle();
    }

    /**
     * Vacio, cerrado y en modo alta.
     */
    reset() {
        if (this.#elements.dialogProject.open) this.#elements.dialogProject.close();
        this.#clear();
    }

    /**
     * "Crear proyecto" (boton y menu): vacio, en modo alta, abierto y con el foco en el nombre.
     */
    openCreate() {
        this.reset();
        this.#openDialog();
    }

    /**
     * Si se estaba editando ese proyecto (lo acaban de borrar), el modal se cierra.
     * @param {string} projectUuid
     */
    resetIfEditing(projectUuid) {
        if (this.#elements.hiddenProjectUuid.value !== projectUuid) return;
        this.reset();
    }

    /**
     * "Editar" en la tabla: el proyecto entra en el formulario y se abre el modal con el foco en el nombre.
     * @param {Object} project tal cual lo da el dashboard (snake_case)
     */
    renderProject(project) {
        this.#elements.hiddenProjectUuid.value = String(project[ProjectsKeyEnum.PROJECT_UUID] ?? "");
        this.#editingProjectId = String(project[ProjectsKeyEnum.PROJECT_ID] ?? "");
        this.#elements.inputProjectName.value = String(project[ProjectsKeyEnum.PROJECT_NAME] ?? "");
        this.#elements.textareaProjectDescription.value = String(project[ProjectsKeyEnum.PROJECT_DESCRIPTION] ?? "");
        this.#renderFormTitle();
        this.renderErrors([]);
        this.#openDialog();
    }

    /**
     * @param {string[]} errors
     */
    renderErrors(errors) {
        this.#elements.pProjectFormErrors.textContent = errors.join(" · ");
        this.#elements.pProjectFormErrors.classList.toggle(CSS_HIDDEN, errors.length === 0);
    }

    // guardando: sin volver a enviar ni cerrar hasta que conteste la API
    renderBusy() {
        this.#elements.buttonProjectSubmit.disabled = true;
        this.#elements.buttonProjectCancel.disabled = true;
    }

    renderIdle() {
        this.#elements.buttonProjectSubmit.disabled = false;
        this.#elements.buttonProjectCancel.disabled = false;
    }

    #openDialog() {
        if (typeof this.#elements.dialogProject.showModal === "function") {
            if (!this.#elements.dialogProject.open) this.#elements.dialogProject.showModal();
        }
        else {
            this.#elements.dialogProject.setAttribute("open", "");
        }
        this.#elements.inputProjectName.focus();
    }

    // el formulario vacio y en alta (sin tocar si el modal esta abierto)
    #clear() {
        this.#elements.formProject.reset();
        this.#elements.hiddenProjectUuid.value = "";
        this.#editingProjectId = "";
        this.#renderFormTitle();
        this.renderErrors([]);
        this.renderIdle();
    }

    /**
     * requestSubmit y no submit(): pasa por #onProjectSubmit.
     */
    #onProjectFormKeydown(event) {
        if (event.key !== "Enter" || !(event.ctrlKey || event.metaKey)) return;

        event.preventDefault();
        this.#elements.formProject.requestSubmit();
    }

    #onProjectSubmit(event) {
        event.preventDefault();
        this.renderErrors([]);
        this.renderBusy();
        const project = {
            projectName: this.#elements.inputProjectName.value,
            projectDescription: this.#elements.textareaProjectDescription.value,
        };
        const projectUuid = this.#elements.hiddenProjectUuid.value;
        if (!projectUuid) {
            this.#dispatcher.dispatch(ProjectsEventEnum.CREATE_PROJECT_REQUESTED, project);
            return;
        }
        this.#dispatcher.dispatch(ProjectsEventEnum.UPDATE_PROJECT_REQUESTED, { projectUuid, ...project });
    }

    /**
     * "Crear proyecto" en el alta; "Editar proyecto #3" al editar. El boton dice lo que va a hacer.
     */
    #renderFormTitle() {
        const isEditing = this.#editingProjectId !== "";
        this.#elements.h2ProjectForm.textContent = isEditing
            ? this.#textFormatter.getFormatted(ProjectsTextEnum.FORM_TITLE_UPDATE, this.#editingProjectId)
            : ProjectsTextEnum.FORM_TITLE_CREATE;
        this.#elements.buttonProjectSubmit.textContent = isEditing ? ProjectsTextEnum.SUBMIT_UPDATE : ProjectsTextEnum.SUBMIT_CREATE;
    }
}
