package postgres

type CredentialsRepository struct {
	db TxManager
}

func NewCredentialsRepository(tx TxManager) *CredentialsRepository {
	return &CredentialsRepository{db: tx}
}

type InboxRepository struct {
	db TxManager
}

func NewInboxRepository(tx TxManager) *InboxRepository {
	return &InboxRepository{db: tx}
}
