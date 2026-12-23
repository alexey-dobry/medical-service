package events

const (
	SourceAuth = "auth_service"
	SourceUser = "user_service"
)

const (
	TypeUserRegistered = "user.registered"
	TypeUserDeleted    = "user.deleted"
	TypeTokenRevoked   = "token.revoked"

	TypeCredentialsCreated  = "credentials.created"
	TypeCredentialsRejected = "credentials.rejected"
)

func DLQTopic(topic string) string { return topic + ".dlq" }

type UserRegistered struct {
	UserID       string `json:"user_id"`
	Email        string `json:"email"`
	PasswordHash string `json:"password_hash"`
	Role         string `json:"role"`
}

type UserDeleted struct {
	UserID string `json:"user_id"`
}

type CredentialsCreated struct {
	UserID string `json:"user_id"`
}

type CredentialsRejected struct {
	UserID string `json:"user_id"`
	Reason string `json:"reason"`
}
