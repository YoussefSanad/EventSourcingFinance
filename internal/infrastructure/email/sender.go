package email

// EmailSender is the interface for sending transactional emails.
type EmailSender interface {
	SendVerificationEmail(to, name, verificationURL string) error
}