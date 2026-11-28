package renewagenttoken

import (
    "siem-backend/src/core/config"

    "siem-backend/src/modules/shared/infrastructure/components/datetimer"
    "siem-backend/src/modules/shared/infrastructure/components/token"
    "siem-backend/src/modules/shared/infrastructure/repositories/configuration"

    "siem-backend/src/modules/agents/domain/enums"
    "siem-backend/src/modules/agents/domain/entities"
    "siem-backend/src/modules/agents/infrastructure/repositories"
    "siem-backend/src/modules/agents/domain/exceptions"
)

// RenewAgentTokenService da a un agente un api_token nuevo: el anterior deja de valer en el acto (el siem-client que lo
// use recibira 401 hasta que se le ponga el nuevo en su .env). El token no se puede recuperar (en BD solo queda su
// sha256): si se pierde, se renueva. Devuelve el nuevo en claro, la unica vez que se ve.
type RenewAgentTokenService struct {
    dateTimer                      *datetimer.DateTimer
    tokenGenerator                 *token.TokenGenerator
    environmentReaderRawRepository *configuration.EnvironmentReaderRawRepository
    agentsReaderSqliteRepository   *repositories.AgentsReaderSqliteRepository
    agentsWriterSqliteRepository   *repositories.AgentsWriterSqliteRepository
}

func RenewAgentTokenServiceGetInstance() *RenewAgentTokenService {
    return &RenewAgentTokenService{
        dateTimer:                      datetimer.GetInstance(),
        tokenGenerator:                 token.GetInstance(),
        environmentReaderRawRepository: configuration.GetInstance(),
        agentsReaderSqliteRepository:   repositories.AgentsReaderSqliteRepositoryGetInstance(),
        agentsWriterSqliteRepository:   repositories.AgentsWriterSqliteRepositoryGetInstance(),
    }
}

// Invoke error: *AgentsException (404) o uno inesperado.
func (s *RenewAgentTokenService) Invoke(renewAgentTokenDto *RenewAgentTokenDto) (*RenewAgentTokenResultDto, error) {
    agentUuid := renewAgentTokenDto.GetAgentUuid()
    agentEntity, err := s.agentsReaderSqliteRepository.GetAgentByAgentUuid(agentUuid)
    if err != nil {
        return nil, err
    }
    if agentEntity == nil {
        return nil, exceptions.NotFoundCustom(config.Tr(enums.AgentsMessageEnum.AGENT_X_NOT_FOUND, agentUuid))
    }

    apiToken := s.tokenGenerator.GetNewToken()
    if _, err := s.agentsWriterSqliteRepository.UpdateApiTokenHashById(
        agentEntity.GetId(), s.tokenGenerator.GetTokenHash(apiToken), s.dateTimer.GetNowDtIntoTargetTz(),
    ); err != nil {
        return nil, err
    }

    // se relee tras el UPDATE para devolver el agente como ha quedado (updated_at nuevo), como UpdateAgentService
    renewedAgentEntity, err := s.agentsReaderSqliteRepository.GetAgentById(agentEntity.GetId())
    if err != nil {
        return nil, err
    }
    return RenewAgentTokenResultDtoFromPrimitives(map[string]any{
        "agent":       entities.ToPrimitivesOrEmpty(renewedAgentEntity),
        "apiToken":    apiToken,
        "endpointUrl": s.environmentReaderRawRepository.GetIngestEndpointUrl(),
    }), nil
}
