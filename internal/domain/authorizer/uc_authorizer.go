package authorizer

import (
	"log/slog"
	"stone/cards/authorizer/internal/domain/entities"
	"stone/cards/authorizer/internal/domain/errors"

	"github.com/google/uuid"
)

const (
	riskAmountLimit      = 10_000.0
	riskAuthorizersLimit = 5
)

type AuthorizerRepository interface {
	InsertAuthorizer(authorizer entities.Authorizer) (uuid.UUID, error)
	GetLastOneMinuteTransactionsFromCard(card string) (int64, error)
}

type RiskRepository interface {
	InsertRisk(risks entities.Risk)
}

type AuthorizerUC struct {
	authorizerRepo AuthorizerRepository
	riskRepo       RiskRepository
}

func (a AuthorizerUC) Authorize(authorize entities.Authorizer) (uuid.UUID, error) {

	id, err := a.authorizerRepo.InsertAuthorizer(authorize)
	if err != nil {
		return uuid.UUID{}, err
	}

	if authorize.Amount > riskAmountLimit {
		slog.Warn("authorize amount > risk amount limit", "authorize amount", authorize.Amount, "risk amount limit", riskAmountLimit)
		a.riskRepo.InsertRisk(entities.Risk{
			CardNumber: authorize.CardNumber,
			Reason:     "high amount",
			Timestamp:  authorize.Timestamp,
		})
		return id, errors.New(entities.ApprovedWithWarning, "transaction marked as suspicious: high amount")
	}

	getLastOneMinute, err := a.authorizerRepo.GetLastOneMinuteTransactionsFromCard(authorize.CardNumber)
	if err != nil {
		return uuid.UUID{}, err
	}

	if getLastOneMinute > riskAuthorizersLimit {
		slog.Warn("has more risk authorizer limit in the last one minutes", "authorize amount", authorize.Amount, "risk amount limit", riskAmountLimit)
		a.riskRepo.InsertRisk(entities.Risk{
			CardNumber: authorize.CardNumber,
			Reason:     "not standard",
			Timestamp:  authorize.Timestamp,
		})
		return id, errors.New(entities.ApprovedWithWarning, "transaction marked as suspicious: not standard")
	}

	return id, nil
}

func NewAuthorizerUC(
	authRepo AuthorizerRepository,
	riskRepo RiskRepository,
) AuthorizerUC {
	return AuthorizerUC{
		authorizerRepo: authRepo,
		riskRepo:       riskRepo,
	}
}
