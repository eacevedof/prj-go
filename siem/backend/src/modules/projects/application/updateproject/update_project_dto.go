package updateproject

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/application"
)

// UpdateProjectDto PUT /api/v1/projects/:project_uuid {project_name, project_description}
type UpdateProjectDto struct {
    application.AbstractInputDto
    projectUuid        string
    projectName        string
    projectDescription string
}

func UpdateProjectDtoFromPrimitives(primitives map[string]any) *UpdateProjectDto {
    return &UpdateProjectDto{
        AbstractInputDto:   application.NewAbstractInputDto(primitives),
        projectUuid:        sharedservices.GetTrimmedString(primitives, "projectUuid"),
        projectName:        sharedservices.GetTrimmedString(primitives, "projectName"),
        projectDescription: sharedservices.GetTrimmedString(primitives, "projectDescription"),
    }
}

func (d *UpdateProjectDto) GetProjectUuid() string {
    return d.projectUuid
}

func (d *UpdateProjectDto) GetProjectName() string {
    return d.projectName
}

func (d *UpdateProjectDto) GetProjectDescription() string {
    return d.projectDescription
}
