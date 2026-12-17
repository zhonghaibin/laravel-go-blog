package events

type UserRegistered struct {
	UserID          int64
	Email           string
	VerificationURL string
}

type UserEmailChanged struct {
	UserID          int64
	Email           string
	VerificationURL string
}
