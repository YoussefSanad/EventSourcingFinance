package tasks

// Input is the payload Step Functions sends to the onboarding Lambda.
// The Task field tells the router which handler to invoke.
// TaskToken is only populated for the send_email step (waitForTaskToken).
type Input struct {
	Task      string `json:"task"`
	UserID    string `json:"user_id"`
	AccountID string `json:"account_id,omitempty"`
	Email     string `json:"email,omitempty"`
	Name      string `json:"name,omitempty"`
	TaskToken string `json:"task_token,omitempty"`
}

// Output is returned to Step Functions after each task completes.
type Output struct {
	UserID    string `json:"user_id"`
	AccountID string `json:"account_id,omitempty"`
}