package tasks

import (
	"context"
	"fmt"

	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/user"
	"github.com/google/uuid"
)

// ErrEmailAlreadyTaken is returned as a typed Step Functions error
// so the state machine can catch it and branch to a 409 response.
const ErrEmailAlreadyTaken = "EmailAlreadyTaken"

func Register(ctx context.Context, svc *application.UserService, in Input) (Output, error) {
	if in.UserID == "" {
		in.UserID = uuid.New().String()
	}

	_, err := svc.Register(ctx, user.RegisterUser{
		UserID: in.UserID,
		Email:  in.Email,
		Name:   in.Name,
	})
	if err != nil {
		return Output{}, fmt.Errorf("register: %w", err)
	}

	return Output{UserID: in.UserID}, nil
}