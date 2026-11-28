package controllers

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/infrastructure/components/httprequester"
    "siem-backend/src/modules/shared/infrastructure/components/httpresponder"
    sharedcontrollers "siem-backend/src/modules/shared/infrastructure/controllers"

    "siem-backend/src/modules/agents/domain/enums"
    "siem-backend/src/modules/agents/application/createagent"
    "siem-backend/src/modules/agents/application/deleteagent"
    "siem-backend/src/modules/agents/application/renewagenttoken"
    "siem-backend/src/modules/agents/application/updateagent"
)

// CreateAgentRestController POST /api/v1/projects/:project_uuid/agents (Bearer del dashboard)
// {agent_name, heartbeat_interval_seconds} -> 201 el agente + su api_token en claro (solo aqui, una vez: en BD queda
// su hash). El mismo caso de uso que ./console agent-create.
type CreateAgentRestController struct {
    sharedcontrollers.AbstractRestController
}

func CreateAgentRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *CreateAgentRestController {
    return &CreateAgentRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *CreateAgentRestController) Invoke(projectUuid string) *httpresponder.HttpResponder {
    dashboardAuthPrimitives, err := c.GetDashboardAuthOrFail()
    if err != nil {
        return c.RespondError(err, "CreateAgentRestController.Invoke")
    }
    httpRequester := c.GetHttpRequester()
    createAgentResultDto, err := createagent.CreateAgentServiceGetInstance().Invoke(
        createagent.CreateAgentDtoFromPrimitives(sharedservices.MergePrimitives(
            httpRequester.GetMetadata(), dashboardAuthPrimitives,
            map[string]any{
                "projectUuid":              projectUuid,
                "agentName":                httpRequester.GetPostString(enums.AgentsKeyEnum.AGENT_NAME),
                "heartbeatIntervalSeconds": httpRequester.GetPostString(enums.AgentsKeyEnum.HEARTBEAT_INTERVAL_SECONDS),
            },
        )),
    )
    if err != nil {
        return c.RespondError(err, "CreateAgentRestController.Invoke")
    }
    return c.RespondCreated(createAgentResultDto.ToArray())
}

// RenewAgentTokenRestController POST /api/v1/agents/:agent_uuid/token (Bearer del dashboard) -> 200 el agente + su
// api_token NUEVO en claro (una vez). El anterior deja de valer: el token no se recupera, se renueva.
type RenewAgentTokenRestController struct {
    sharedcontrollers.AbstractRestController
}

func RenewAgentTokenRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *RenewAgentTokenRestController {
    return &RenewAgentTokenRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *RenewAgentTokenRestController) Invoke(agentUuid string) *httpresponder.HttpResponder {
    dashboardAuthPrimitives, err := c.GetDashboardAuthOrFail()
    if err != nil {
        return c.RespondError(err, "RenewAgentTokenRestController.Invoke")
    }
    renewAgentTokenResultDto, err := renewagenttoken.RenewAgentTokenServiceGetInstance().Invoke(
        renewagenttoken.RenewAgentTokenDtoFromPrimitives(sharedservices.MergePrimitives(
            c.GetHttpRequester().GetMetadata(), dashboardAuthPrimitives, map[string]any{"agentUuid": agentUuid},
        )),
    )
    if err != nil {
        return c.RespondError(err, "RenewAgentTokenRestController.Invoke")
    }
    return c.RespondOk(renewAgentTokenResultDto.ToArray())
}

// UpdateAgentRestController PUT /api/v1/agents/:agent_uuid (Bearer del dashboard)
// {agent_name, heartbeat_interval_seconds, is_enabled} -> 200 el agente (sin token: ese no cambia).
type UpdateAgentRestController struct {
    sharedcontrollers.AbstractRestController
}

func UpdateAgentRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *UpdateAgentRestController {
    return &UpdateAgentRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *UpdateAgentRestController) Invoke(agentUuid string) *httpresponder.HttpResponder {
    dashboardAuthPrimitives, err := c.GetDashboardAuthOrFail()
    if err != nil {
        return c.RespondError(err, "UpdateAgentRestController.Invoke")
    }
    httpRequester := c.GetHttpRequester()
    updateAgentResultDto, err := updateagent.UpdateAgentServiceGetInstance().Invoke(
        updateagent.UpdateAgentDtoFromPrimitives(sharedservices.MergePrimitives(
            httpRequester.GetMetadata(), dashboardAuthPrimitives,
            map[string]any{
                "agentUuid":                agentUuid,
                "agentName":                httpRequester.GetPostString(enums.AgentsKeyEnum.AGENT_NAME),
                "heartbeatIntervalSeconds": httpRequester.GetPostString(enums.AgentsKeyEnum.HEARTBEAT_INTERVAL_SECONDS),
                "isEnabled":                httpRequester.GetPost()[enums.AgentsKeyEnum.IS_ENABLED],
            },
        )),
    )
    if err != nil {
        return c.RespondError(err, "UpdateAgentRestController.Invoke")
    }
    return c.RespondOk(updateAgentResultDto.ToArray())
}

// DeleteAgentRestController DELETE /api/v1/agents/:agent_uuid (Bearer del dashboard) -> {agent_uuid}
type DeleteAgentRestController struct {
    sharedcontrollers.AbstractRestController
}

func DeleteAgentRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *DeleteAgentRestController {
    return &DeleteAgentRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *DeleteAgentRestController) Invoke(agentUuid string) *httpresponder.HttpResponder {
    dashboardAuthPrimitives, err := c.GetDashboardAuthOrFail()
    if err != nil {
        return c.RespondError(err, "DeleteAgentRestController.Invoke")
    }
    deleteAgentResultDto, err := deleteagent.DeleteAgentServiceGetInstance().Invoke(
        deleteagent.DeleteAgentDtoFromPrimitives(sharedservices.MergePrimitives(
            c.GetHttpRequester().GetMetadata(), dashboardAuthPrimitives, map[string]any{"agentUuid": agentUuid},
        )),
    )
    if err != nil {
        return c.RespondError(err, "DeleteAgentRestController.Invoke")
    }
    return c.RespondOk(deleteAgentResultDto.ToArray())
}
