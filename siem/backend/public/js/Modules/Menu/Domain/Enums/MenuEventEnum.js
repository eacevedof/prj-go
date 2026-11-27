export const MenuEventEnum = Object.freeze({
    // {projectUuid}: se cambio el proyecto en curso en el desplegable del menu
    CURRENT_PROJECT_CHANGED: "menu.current-project-changed",
    // {menuAction, projectUuid}: "Crear proyecto / agente / monitor": su modal, en la pantalla en la que se esta
    CREATE_REQUESTED: "menu.create-requested",
});
