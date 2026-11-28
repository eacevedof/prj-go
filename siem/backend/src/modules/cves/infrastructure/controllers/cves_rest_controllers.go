package controllers

import (
    sharedservices "siem-backend/src/modules/shared/domain/services"
    "siem-backend/src/modules/shared/infrastructure/components/httprequester"
    "siem-backend/src/modules/shared/infrastructure/components/httpresponder"
    sharedcontrollers "siem-backend/src/modules/shared/infrastructure/controllers"

    "siem-backend/src/modules/cves/application/getcve"
    "siem-backend/src/modules/cves/application/getcves"
)

// Los dos controllers REST de cves (pantalla CVE del panel): Bearer del dashboard -> servicio -> responder. Los errores
// controlados (400, 401, 404) viajan tal cual (RespondError).

// GetCvesRestController GET /api/v1/cves -> {checked_at, next_check_at, check_interval_seconds, components: [...]}
type GetCvesRestController struct {
    sharedcontrollers.AbstractRestController
}

func GetCvesRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *GetCvesRestController {
    return &GetCvesRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *GetCvesRestController) Invoke() *httpresponder.HttpResponder {
    dashboardAuthPrimitives, err := c.GetDashboardAuthOrFail()
    if err != nil {
        return c.RespondError(err, "GetCvesRestController.Invoke")
    }
    getCvesResultDto, err := getcves.GetCvesServiceGetInstance().Invoke(
        getcves.GetCvesDtoFromPrimitives(sharedservices.MergePrimitives(c.GetHttpRequester().GetMetadata(), dashboardAuthPrimitives)),
    )
    if err != nil {
        return c.RespondError(err, "GetCvesRestController.Invoke")
    }
    return c.RespondOk(getCvesResultDto.ToArray())
}

// GetCveRestController GET /api/v1/cves/:cve_id -> la ficha de la vulnerabilidad y a que piezas afecta
type GetCveRestController struct {
    sharedcontrollers.AbstractRestController
}

func GetCveRestControllerGetInstance(httpRequester *httprequester.HttpRequester) *GetCveRestController {
    return &GetCveRestController{AbstractRestController: sharedcontrollers.NewAbstractRestController(httpRequester)}
}

func (c *GetCveRestController) Invoke(cveId string) *httpresponder.HttpResponder {
    dashboardAuthPrimitives, err := c.GetDashboardAuthOrFail()
    if err != nil {
        return c.RespondError(err, "GetCveRestController.Invoke")
    }
    getCveResultDto, err := getcve.GetCveServiceGetInstance().Invoke(
        getcve.GetCveDtoFromPrimitives(sharedservices.MergePrimitives(
            c.GetHttpRequester().GetMetadata(), dashboardAuthPrimitives, map[string]any{"cveId": cveId},
        )),
    )
    if err != nil {
        return c.RespondError(err, "GetCveRestController.Invoke")
    }
    return c.RespondOk(getCveResultDto.ToArray())
}
