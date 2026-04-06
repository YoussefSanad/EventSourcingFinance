package tasks

import (
	"context"
	"fmt"

	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
)

func Verify(ctx context.Context, svc *application.UserService, in Input) (Output, error) {
	if err := svc.VerifyEmail(ctx, in.UserID); err != nil {
		return Output{}, fmt.Errorf("verify: %w", err)
	}

	return Output{UserID: in.UserID}, nil
}