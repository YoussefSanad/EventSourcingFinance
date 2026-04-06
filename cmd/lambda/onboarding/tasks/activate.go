package tasks

import (
	"context"
	"fmt"

	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
	"github.com/google/uuid"
)

func Activate(ctx context.Context, svc *application.UserService, in Input) (Output, error) {
	if in.AccountID == "" {
		in.AccountID = uuid.New().String()
	}

	if err := svc.ActivateUser(ctx, in.UserID, in.AccountID); err != nil {
		return Output{}, fmt.Errorf("activate: %w", err)
	}

	return Output{UserID: in.UserID, AccountID: in.AccountID}, nil
}