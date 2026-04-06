package email

import "sync"

// MockEmailSender captures sent emails in memory — no network calls.
// Use in tests to assert that the right email was sent.
type MockEmailSender struct {
	mu   sync.Mutex
	sent []SentEmail
}

// SentEmail holds the arguments of a single SendVerificationEmail call.
type SentEmail struct {
	To              string
	Name            string
	VerificationURL string
}

func NewMockEmailSender() *MockEmailSender {
	return &MockEmailSender{}
}

func (m *MockEmailSender) SendVerificationEmail(to, name, verificationURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, SentEmail{To: to, Name: name, VerificationURL: verificationURL})
	return nil
}

// LastSent returns the most recently sent email, or nil if none were sent.
func (m *MockEmailSender) LastSent() *SentEmail {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.sent) == 0 {
		return nil
	}
	e := m.sent[len(m.sent)-1]
	return &e
}

// SentCount returns the total number of emails sent.
func (m *MockEmailSender) SentCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sent)
}

// Reset clears captured emails between tests.
func (m *MockEmailSender) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = nil
}