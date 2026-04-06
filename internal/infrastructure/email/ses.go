package email

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

// SESEmailSender sends emails via AWS SES v2.
type SESEmailSender struct {
	client    *sesv2.Client
	fromEmail string
}

func NewSESEmailSender(cfg aws.Config, fromEmail string) *SESEmailSender {
	return &SESEmailSender{
		client:    sesv2.NewFromConfig(cfg),
		fromEmail: fromEmail,
	}
}

func (s *SESEmailSender) SendVerificationEmail(to, name, verificationURL string) error {
	body := fmt.Sprintf(
		"Hi %s,\n\nPlease verify your email by clicking the link below:\n\n%s\n\nThis link expires in 7 days.\n",
		name, verificationURL,
	)

	_, err := s.client.SendEmail(context.Background(), &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(s.fromEmail),
		Destination: &types.Destination{
			ToAddresses: []string{to},
		},
		Content: &types.EmailContent{
			Simple: &types.Message{
				Subject: &types.Content{
					Data:    aws.String("Verify your email address"),
					Charset: aws.String("UTF-8"),
				},
				Body: &types.Body{
					Text: &types.Content{
						Data:    aws.String(body),
						Charset: aws.String("UTF-8"),
					},
				},
			},
		},
	})
	return err
}