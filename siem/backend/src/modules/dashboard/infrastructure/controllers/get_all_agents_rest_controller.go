package controllers

import (
    "errors"

    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/infrastructure/components/httprequester"
    "siem-backend/src/modules/shared/infrastructure/components/httpresponder"
    sharedcontrollers "siem-backend/src/modules/shared/infrastructure/controllers"

    "siem-backend/src/modules/dashboard/application/getallagents"
    "siem-backend/src/modules/dashboard/domain/exceptions"
)

// GetAllAgentsRestController GET /api/v1/agents  (Bearer del dashboard) -> {server_now, agents}
type GetAllAgentsRestController struct {
    sharedcontrollers.AbstractRestController
}

func GetAllAgentsRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *GetAllAgentsRestController {
    return &GetAllAgentsRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *GetAllAgentsRestController) Invoke() *httpresponder.HttpResponder {
    getAllAgentsResultDto, err := c.getAllAgentsResultDto()
    if err == nil {
        return c.RespondOk(getAllAgentsResultDto.ToArray())
    }

    var dashboardException *exceptions.DashboardException
    if errors.As(err, &dashboardException) {
        return c.RespondDomainError(dashboardException)
    }
    return c.RespondUnexpectedError(err, "GetAllAgentsRestController.Invoke")
}

func (c *GetAllAgentsRestController) getAllAgentsResultDto() (*getallagents.GetAllAgentsResultDto, error) {
    dashboardAuthPrimitives, err := c.GetDashboardAuthOrFail()
    if err != nil {
        return nil, err
    }
    return getallagents.GetAllAgentsServiceGetInstance().Invoke(
        getallagents.GetAllAgentsDtoFromPrimitives(sharedservices.MergePrimitives(
            c.GetHttpRequester().GetMetadata(),
            dashboardAuthPrimitives,
        )),
    )
}
