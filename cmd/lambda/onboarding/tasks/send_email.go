package tasks

import (
	"context"
	"fmt"
	"net/url"
	"os"

	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
	"github.com/YoussefSanad/eventsourcingfinance/internal/infrastructure/email"
)

func SendEmail(ctx context.Context, svc *application.UserService, sender email.EmailSender, in Input) (Output, error) {
	u, err := svc.GetUser(ctx, in.UserID)
	if err != nil {
		return Output{}, fmt.Errorf("send_email: load user: %w", err)
	}

	// Build the verification URL — task token + user ID so the verify Lambda
	// knows which execution to resume and which user to verify.
	baseURL := os.Getenv("VERIFY_BASE_URL")
	verifyURL := fmt.Sprintf("%s/verify?token=%s&user_id=%s",
		baseURL,
		url.QueryEscape(in.TaskToken),
		url.QueryEscape(in.UserID),
	)

	if err := sender.SendVerificationEmail(u.Email(), u.Name(), verifyURL); err != nil {
		return Output{}, fmt.Errorf("send_email: send failed: %w", err)
	}

	// Record the event in the user aggregate
	if err := svc.RecordVerificationSent(ctx, in.UserID); err != nil {
		return Output{}, fmt.Errorf("send_email: record event: %w", err)
	}

	return Output{UserID: in.UserID}, nil
}