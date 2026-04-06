package tasks

import (
	"context"
	"fmt"

	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
)

func Expire(ctx context.Context, svc *application.UserService, in Input) (Output, error) {
	if err := svc.ExpireVerification(ctx, in.UserID); err != nil {
		return Output{}, fmt.Errorf("expire: %w", err)
	}

	return Output{UserID: in.UserID}, nil
}