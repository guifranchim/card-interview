package ctrl

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"time"

	"stone/cards/authorizer/internal/adapter/ctrl/schema"
	"stone/cards/authorizer/internal/domain/entities"
	"stone/cards/authorizer/internal/domain/errors"

	"github.com/google/uuid"
)

type AuthorizerUseCase interface {
	Authorize(authorizer entities.Authorizer) (uuid.UUID, error)
}

type AuthorizerCtrl struct {
	authorizerUC AuthorizerUseCase
}

func (a AuthorizerCtrl) Authorize(payload json.RawMessage) schema.AuthorizerResponse {
	var p schema.AuthorizerInput

	dec := json.NewDecoder(bytes.NewBuffer(payload))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&p); err != nil {
		slog.Error("error decoding payload", "error: ", err)
		return schema.AuthorizerResponse{
			Status: entities.Reject,
			Error:  errors.ErrInvalidPayload,
		}
	}

	t, err := time.Parse(time.RFC3339, p.Timestamp)
	if err != nil {
		slog.Error("error parsing timestamp", "error: ", err)
		return schema.AuthorizerResponse{
			Status: entities.Reject,
			Error:  errors.ErrTimestampNotValid,
		}
	}

	if t.After(time.Now()) {
		slog.Warn("timestamp is on the future")
		return schema.AuthorizerResponse{
			Status: entities.Reject,
			Error:  errors.ErrTimestampOnTheFuture,
		}
	}

	id, err := a.authorizerUC.Authorize(entities.Authorizer{
		CardNumber: p.CardNumber,
		Amount:     p.Amount,
		Currency:   p.Currency,
		Merchant:   p.Merchant,
		Timestamp:  t,
	})
	if err != nil {
		if e, ok := err.(errors.ErrorReturn); ok {
			return schema.AuthorizerResponse{
				AuthorizeID: id.String(),
				Status:      e.Status,
				Warning:     e.Warning,
			}
		}
		slog.Error("error authorize UC", "error: ", err)
		return schema.AuthorizerResponse{
			Status: entities.Reject,
			Error:  errors.ErrInvalidPayload,
		}
	}

	return schema.AuthorizerResponse{
		AuthorizeID: id.String(),
		Status:      entities.Approved,
	}
}

func NewAuthorizerCtrl(authorizerUC AuthorizerUseCase) AuthorizerCtrl {
	return AuthorizerCtrl{
		authorizerUC: authorizerUC,
	}
}
