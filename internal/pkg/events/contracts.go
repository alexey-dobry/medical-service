package events

const (
	SourceAuth = "auth_service"
	SourceUser = "user_service"
)

const (
	TypeUserRegistered = "user.registered"
	TypeTokenRevoked   = "token.revoked"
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
